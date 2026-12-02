package netdata

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"
)

// ChartMeta is a lightweight summary returned by search endpoints.
type ChartMeta struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Units string `json:"units"`
}

// ChartDiscoveryRow provides chart metadata for fast WebUI discovery and filtering.
type ChartDiscoveryRow struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Family  string `json:"family"`
	Context string `json:"context"`
	Units   string `json:"units"`
}

// ChartCache caches /api/v1/charts metadata for a single Netdata endpoint.
type ChartCache struct {
	Client *Client
	TTL    time.Duration

	mu        sync.RWMutex
	charts    map[string]ChartDef
	fetchedAt time.Time
	fetchErr  error
}

func (cc *ChartCache) client() *Client {
	if cc.Client == nil {
		return &Client{}
	}
	return cc.Client
}

func (cc *ChartCache) ttl() time.Duration {
	if cc.TTL <= 0 {
		return 5 * time.Minute
	}
	return cc.TTL
}

// SetClient updates the underlying client and invalidates cache if endpoint changed.
func (cc *ChartCache) SetClient(c *Client) {
	if cc == nil {
		return
	}
	cc.mu.Lock()
	defer cc.mu.Unlock()
	old := cc.Client
	cc.Client = c
	if c == nil {
		cc.charts = nil
		cc.fetchErr = nil
		cc.fetchedAt = time.Time{}
		return
	}
	changed := old == nil ||
		strings.TrimSpace(old.BaseURL) != strings.TrimSpace(c.BaseURL) ||
		strings.TrimSpace(old.APIKey) != strings.TrimSpace(c.APIKey)
	if changed {
		cc.charts = nil
		cc.fetchErr = nil
		cc.fetchedAt = time.Time{}
	}
}

// Refresh forces a fetch of /api/v1/charts.
func (cc *ChartCache) Refresh(ctx context.Context) error {
	c := cc.client()
	charts, err := c.FetchCharts(ctx)
	if ctx.Err() != nil {
		return ctx.Err()
	}
	cc.mu.Lock()
	defer cc.mu.Unlock()
	cc.fetchErr = err
	if err != nil {
		return err
	}
	cc.charts = charts
	cc.fetchedAt = time.Now()
	return nil
}

// Charts returns cached chart definitions, refreshing when empty or expired.
func (cc *ChartCache) Charts(ctx context.Context) (map[string]ChartDef, error) {
	cc.mu.RLock()
	stale := cc.charts == nil || time.Since(cc.fetchedAt) > cc.ttl()
	if !stale && cc.fetchErr == nil {
		charts := cc.charts
		cc.mu.RUnlock()
		return charts, nil
	}
	cc.mu.RUnlock()

	if refreshErr := cc.Refresh(ctx); refreshErr != nil {
		cc.mu.RLock()
		defer cc.mu.RUnlock()
		if cc.charts != nil {
			return cc.charts, nil
		}
		return nil, refreshErr
	}
	cc.mu.RLock()
	defer cc.mu.RUnlock()
	return cc.charts, nil
}

// SearchCharts filters charts by ID, title, or family substring.
func (cc *ChartCache) SearchCharts(ctx context.Context, query string, limit int) ([]ChartMeta, error) {
	all, err := cc.Charts(ctx)
	if err != nil {
		return nil, err
	}
	if limit <= 0 {
		limit = 80
	}
	q := strings.ToLower(strings.TrimSpace(query))
	var out []ChartMeta
	for id, ch := range all {
		title := ch.Title
		if title == "" {
			title = ch.Name
		}
		if q != "" {
			if !strings.Contains(strings.ToLower(id), q) &&
				!strings.Contains(strings.ToLower(title), q) &&
				!strings.Contains(strings.ToLower(ch.Family), q) {
				continue
			}
		}
		out = append(out, ChartMeta{ID: id, Title: title, Units: ch.Units})
		if len(out) >= limit {
			break
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

// ListChartDiscovery returns all chart discovery rows sorted by ID.
func (cc *ChartCache) ListChartDiscovery(ctx context.Context) ([]ChartDiscoveryRow, error) {
	all, err := cc.Charts(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]ChartDiscoveryRow, 0, len(all))
	for id, ch := range all {
		title := ch.Title
		if title == "" {
			title = ch.Name
		}
		out = append(out, ChartDiscoveryRow{
			ID:      id,
			Title:   title,
			Family:  ch.Family,
			Context: ch.Context,
			Units:   ch.Units,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

// ChartByID fetches a single chart definition from the cache.
func (cc *ChartCache) ChartByID(ctx context.Context, id string) (*ChartDef, error) {
	all, err := cc.Charts(ctx)
	if err != nil {
		return nil, err
	}
	ch, ok := all[id]
	if !ok {
		return nil, fmt.Errorf("chart not found: %s", id)
	}
	return &ch, nil
}

// CachePool manages per-endpoint ChartCache instances with shared TTL.
type CachePool struct {
	TTL    time.Duration
	mu     sync.Mutex
	caches map[string]*ChartCache
}

// NewCachePool constructs a multi-node chart cache pool.
func NewCachePool(ttl time.Duration) *CachePool {
	if ttl <= 0 {
		ttl = 5 * time.Minute
	}
	return &CachePool{
		TTL:    ttl,
		caches: make(map[string]*ChartCache),
	}
}

// For returns a cached ChartCache for the given Netdata baseURL and apiKey.
func (p *CachePool) For(baseURL, apiKey string) *ChartCache {
	key := strings.TrimRight(strings.TrimSpace(baseURL), "/") + "\x00" + strings.TrimSpace(apiKey)
	p.mu.Lock()
	defer p.mu.Unlock()
	if cc, ok := p.caches[key]; ok {
		return cc
	}
	cc := &ChartCache{
		Client: &Client{BaseURL: strings.TrimSpace(baseURL), APIKey: apiKey},
		TTL:    p.TTL,
	}
	p.caches[key] = cc
	return cc
}
