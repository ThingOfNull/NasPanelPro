package netdata

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// ProbeResult holds connectivity and host metadata returned by /api/nodes/:id/test.
type ProbeResult struct {
	Version    string `json:"version"`
	Hostname   string `json:"hostname,omitempty"`
	OSName     string `json:"os_name,omitempty"`
	Cores      string `json:"cores_total,omitempty"`
	RAMTotal   string `json:"ram_total,omitempty"`
	ChartCount int    `json:"chart_count"`
	OK         bool   `json:"ok"`
	Error      string `json:"error,omitempty"`
}

// Probe verifies Netdata reachability via /api/v1/info and /api/v1/charts.
func (c *Client) Probe(ctx context.Context) ProbeResult {
	base := strings.TrimRight(strings.TrimSpace(c.BaseURL), "/")
	if base == "" {
		return ProbeResult{Error: "empty base url"}
	}
	cl := c.httpClient()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/api/v1/info", nil)
	if err != nil {
		return ProbeResult{Error: err.Error()}
	}
	req.Header.Set("Accept", "application/json")
	c.applyAuth(req)
	resp, err := cl.Do(req)
	if err != nil {
		return ProbeResult{Error: err.Error()}
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		slurp, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return ProbeResult{Error: fmt.Sprintf("info HTTP %s: %s", resp.Status, strings.TrimSpace(string(slurp)))}
	}
	var info map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return ProbeResult{Error: "info json: " + err.Error()}
	}

	res := ProbeResult{}
	if v, ok := info["version"].(string); ok {
		res.Version = v
	}
	if hosts, ok := info["mirrored_hosts"].([]any); ok && len(hosts) > 0 {
		if h, ok := hosts[0].(string); ok {
			res.Hostname = h
		}
	}
	if v, ok := info["os_name"].(string); ok {
		res.OSName = v
	}
	if v, ok := info["cores_total"].(string); ok {
		res.Cores = v
	}
	if v, ok := info["ram_total"].(string); ok {
		res.RAMTotal = v
	}

	charts, err := c.FetchCharts(ctx)
	if err != nil {
		res.Error = "charts: " + err.Error()
		return res
	}
	res.ChartCount = len(charts)
	res.OK = true
	return res
}
