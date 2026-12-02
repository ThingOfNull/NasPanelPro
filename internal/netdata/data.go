package netdata

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
)

// ChartDataSeries represents chronological time-series data plus the latest valid reading per dimension.
type ChartDataSeries struct {
	Labels     []string             `json:"labels"`
	Timestamps []int64              `json:"timestamps,omitempty"`
	Series     map[string][]float64 `json:"series"`
	Latest     map[string]float64   `json:"latest"`
}

// DataOpts controls Netdata /api/v1/data query parameters.
type DataOpts struct {
	After  string // e.g. "-10" or "-180"
	Points int    // e.g. 5 or 90
	Group  string // default "average"
}

func (o DataOpts) normalized() DataOpts {
	if o.After == "" {
		o.After = "-10"
	}
	if o.Points <= 0 {
		o.Points = 5
	}
	if o.Group == "" {
		o.Group = "average"
	}
	return o
}

// buildDataURL constructs the /api/v1/data request URL with options=flip so rows are strictly chronological (oldest -> newest).
func buildDataURL(baseURL, chart string, opts DataOpts) (*url.URL, error) {
	base := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	u, err := url.Parse(base + "/api/v1/data")
	if err != nil {
		return nil, err
	}
	q := u.Query()
	q.Set("chart", chart)
	q.Set("after", opts.After)
	q.Set("points", fmt.Sprintf("%d", opts.Points))
	q.Set("group", opts.Group)
	q.Set("options", "flip")
	u.RawQuery = q.Encode()
	return u, nil
}

// FetchChartData fetches the latest non-null values for each dimension of a chart.
func (c *Client) FetchChartData(ctx context.Context, chart string, opts DataOpts) (map[string]float64, error) {
	opts = opts.normalized()
	u, err := buildDataURL(c.BaseURL, chart, opts)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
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
		return nil, fmt.Errorf("netdata data %s: HTTP %s: %s", chart, resp.Status, strings.TrimSpace(string(slurp)))
	}
	var root map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&root); err != nil {
		return nil, fmt.Errorf("chart %s: %w", chart, err)
	}
	return ParseDataLabelsValues(root)
}

// FetchChartSeries fetches chronological time-series data for a chart.
func (c *Client) FetchChartSeries(ctx context.Context, chart string, opts DataOpts) (*ChartDataSeries, error) {
	opts = opts.normalized()
	u, err := buildDataURL(c.BaseURL, chart, opts)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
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
		return nil, fmt.Errorf("netdata data %s: HTTP %s: %s", chart, resp.Status, strings.TrimSpace(string(slurp)))
	}
	var root map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&root); err != nil {
		return nil, fmt.Errorf("chart %s: %w", chart, err)
	}
	return ParseDataTimeSeries(root)
}

// DataSnapshot maps chartID -> dimension -> latest value.
type DataSnapshot map[string]map[string]float64

// FetchChartsData concurrently fetches latest data for multiple unique charts.
func (c *Client) FetchChartsData(ctx context.Context, charts []string, opts DataOpts) (DataSnapshot, error) {
	seen := make(map[string]struct{})
	var uniq []string
	for _, id := range charts {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		uniq = append(uniq, id)
	}
	if len(uniq) == 0 {
		return DataSnapshot{}, nil
	}

	var mu sync.Mutex
	out := make(DataSnapshot)
	var firstErr error

	var wg sync.WaitGroup
	sem := make(chan struct{}, 16)
	for _, ch := range uniq {
		wg.Add(1)
		go func(chartID string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			cols, err := c.FetchChartData(ctx, chartID, opts)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				if firstErr == nil {
					firstErr = err
				}
				return
			}
			out[chartID] = cols
		}(ch)
	}
	wg.Wait()
	if len(out) == 0 && firstErr != nil {
		return nil, firstErr
	}
	return out, nil
}
