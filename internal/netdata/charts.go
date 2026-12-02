// Package netdata implements discovery, metadata caching, and time-series fetching for Netdata HTTP APIs.
package netdata

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"sort"
	"strings"
	"time"
)

var sharedTransport = &http.Transport{
	DialContext: (&net.Dialer{
		Timeout:   5 * time.Second,
		KeepAlive: 30 * time.Second,
	}).DialContext,
	MaxIdleConns:        100,
	MaxIdleConnsPerHost: 32,
	IdleConnTimeout:     90 * time.Second,
}

var defaultHTTPClient = &http.Client{
	Transport: sharedTransport,
	Timeout:   10 * time.Second,
}

// ChartDef mirrors a chart entry from Netdata /api/v1/charts.
type ChartDef struct {
	ID         string                    `json:"id"`
	Name       string                    `json:"name"`
	Title      string                    `json:"title"`
	Family     string                    `json:"family"`
	Context    string                    `json:"context"`
	Units      string                    `json:"units"`
	Type       string                    `json:"type"`
	Dimensions map[string]DimensionEntry `json:"dimensions"`
}

// DimensionEntry holds arbitrary metadata for a Netdata chart dimension.
type DimensionEntry map[string]any

// UnmarshalJSON decodes a dimension object into a flat map.
func (d *DimensionEntry) UnmarshalJSON(b []byte) error {
	if len(b) == 0 || string(b) == "null" {
		*d = nil
		return nil
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		return err
	}
	*d = m
	return nil
}

// DimensionInfo describes a chart dimension's canonical ID and display name.
type DimensionInfo struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Client is a lightweight reusable Netdata HTTP client.
type Client struct {
	BaseURL    string
	HTTPClient *http.Client
	APIKey     string
}

func (c *Client) httpClient() *http.Client {
	if c != nil && c.HTTPClient != nil {
		return c.HTTPClient
	}
	return defaultHTTPClient
}

func (c *Client) applyAuth(req *http.Request) {
	if c == nil || strings.TrimSpace(c.APIKey) == "" {
		return
	}
	req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(c.APIKey))
}

// FetchCharts retrieves GET /api/v1/charts and decodes all chart definitions.
func (c *Client) FetchCharts(ctx context.Context) (map[string]ChartDef, error) {
	base := strings.TrimRight(strings.TrimSpace(c.BaseURL), "/")
	if base == "" {
		return nil, fmt.Errorf("empty netdata base url")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/api/v1/charts", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	c.applyAuth(req)
	resp, err := c.httpClient().Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		slurp, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		return nil, fmt.Errorf("netdata charts: HTTP %s: %s", resp.Status, strings.TrimSpace(string(slurp)))
	}
	return DecodeChartsResponse(resp.Body)
}

// DecodeChartsResponse parses Netdata /api/v1/charts (both wrapped and flat formats).
func DecodeChartsResponse(r io.Reader) (map[string]ChartDef, error) {
	dec := json.NewDecoder(r)
	var root map[string]json.RawMessage
	if err := dec.Decode(&root); err != nil {
		return nil, err
	}
	if raw, ok := root["charts"]; ok {
		var out map[string]ChartDef
		if err := json.Unmarshal(raw, &out); err != nil {
			return nil, fmt.Errorf("decode .charts: %w", err)
		}
		return out, nil
	}
	out := make(map[string]ChartDef)
	skip := map[string]struct{}{
		"hostname": {}, "version": {}, "release_channel": {},
		"os": {}, "timezone": {}, "abbrev_timezone": {},
	}
	for k, v := range root {
		if _, s := skip[k]; s {
			continue
		}
		var ch ChartDef
		if err := json.Unmarshal(v, &ch); err != nil {
			continue
		}
		if ch.ID == "" {
			ch.ID = k
		}
		out[k] = ch
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no charts found in response")
	}
	return out, nil
}

// DimensionIDs returns sorted dimension keys (preferring display names when distinct or IDs).
func DimensionIDs(c *ChartDef) []string {
	infos := DimensionInfos(c)
	out := make([]string, 0, len(infos))
	for _, d := range infos {
		if d.Name != "" {
			out = append(out, d.Name)
		} else {
			out = append(out, d.ID)
		}
	}
	return out
}

// DimensionInfos returns sorted DimensionInfo records with both id and display name.
func DimensionInfos(c *ChartDef) []DimensionInfo {
	if c == nil || len(c.Dimensions) == 0 {
		return nil
	}
	keys := make([]string, 0, len(c.Dimensions))
	for k := range c.Dimensions {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make([]DimensionInfo, 0, len(keys))
	for _, k := range keys {
		name := strings.TrimSpace(DimensionStringField(c.Dimensions[k], "name"))
		if name == "" {
			name = k
		}
		out = append(out, DimensionInfo{ID: k, Name: name})
	}
	return out
}

// ApplyDimensionAliases augments a dimension map so keys can be looked up by either Netdata dimension ID or display Name.
func ApplyDimensionAliases[V any](ch *ChartDef, m map[string]V) {
	if ch == nil || len(ch.Dimensions) == 0 || len(m) == 0 {
		return
	}
	for id, entry := range ch.Dimensions {
		name := strings.TrimSpace(DimensionStringField(entry, "name"))
		if name == "" || name == id {
			continue
		}
		if v, ok := m[name]; ok {
			if _, exists := m[id]; !exists {
				m[id] = v
			}
		} else if v, ok := m[id]; ok {
			if _, exists := m[name]; !exists {
				m[name] = v
			}
		}
	}
}

// DimensionStringField reads a string metadata field (such as "name") from a DimensionEntry.
func DimensionStringField(entry DimensionEntry, field string) string {
	if entry == nil {
		return ""
	}
	v, ok := entry[field]
	if !ok || v == nil {
		return ""
	}
	switch t := v.(type) {
	case string:
		return t
	default:
		return fmt.Sprint(t)
	}
}
