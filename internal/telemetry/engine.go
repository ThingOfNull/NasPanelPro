package telemetry

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
	"time"

	"naspanel/internal/layout"
	"naspanel/internal/metricexpr"
	"naspanel/internal/netdata"
	"naspanel/internal/nodes"
)

// NamedValue is a labeled numeric value (used by histograms & legends).
type NamedValue struct {
	Name      string  `json:"name"`
	Value     float64 `json:"value"`
	Formatted string  `json:"formatted"`
}

// NamedSeries is a chronological data series for line charts & sparklines.
type NamedSeries struct {
	Name      string     `json:"name"`
	Points    []*float64 `json:"points"` // nil encodes missing/NaN cleanly in JSON
	Latest    *float64   `json:"latest,omitempty"`
	Formatted string     `json:"formatted"`
}

// WidgetLiveData is the canonical, pre-evaluated telemetry payload for one widget.
type WidgetLiveData struct {
	WidgetID   string        `json:"widget_id"`
	OK         bool          `json:"ok"`
	Error      string        `json:"error,omitempty"`
	Value      *float64      `json:"value,omitempty"`
	Formatted  string        `json:"formatted"`
	Unit       string        `json:"unit,omitempty"`
	ChartUnits string        `json:"chart_units,omitempty"`
	Series     []NamedSeries `json:"series,omitempty"`
	Bars       []NamedValue  `json:"bars,omitempty"`
	UpdatedAt  int64         `json:"updated_at"`
}

// LiveSnapshot contains evaluated data for every widget in the active layout.
type LiveSnapshot struct {
	Timestamp int64                     `json:"timestamp"`
	Widgets   map[string]WidgetLiveData `json:"widgets"`
}

// Engine polls Netdata endpoints and evaluates every widget into LiveSnapshot.
type Engine struct {
	LayoutStore *layout.Store
	NodesStore  *nodes.Store
	CachePool   *netdata.CachePool

	mu   sync.RWMutex
	snap LiveSnapshot

	subMu sync.Mutex
	subs  map[uint64]chan LiveSnapshot
	seq   uint64

	wakeCh chan struct{}
}

// NewEngine constructs a telemetry engine backed by the shared stores.
func NewEngine(ls *layout.Store, ns *nodes.Store, pool *netdata.CachePool) *Engine {
	if pool == nil {
		pool = netdata.NewCachePool(5 * time.Minute)
	}
	return &Engine{
		LayoutStore: ls,
		NodesStore:  ns,
		CachePool:   pool,
		snap:        LiveSnapshot{Widgets: map[string]WidgetLiveData{}},
		subs:        make(map[uint64]chan LiveSnapshot),
		wakeCh:      make(chan struct{}, 1),
	}
}

// TriggerPoll requests an immediate telemetry refresh.
func (e *Engine) TriggerPoll() {
	select {
	case e.wakeCh <- struct{}{}:
	default:
	}
}

// Snapshot returns the most recent LiveSnapshot.
func (e *Engine) Snapshot() LiveSnapshot {
	e.mu.RLock()
	defer e.mu.RUnlock()
	cp := LiveSnapshot{
		Timestamp: e.snap.Timestamp,
		Widgets:   make(map[string]WidgetLiveData, len(e.snap.Widgets)),
	}
	for k, v := range e.snap.Widgets {
		cp.Widgets[k] = v
	}
	return cp
}

// Subscribe registers a buffered channel that receives each new LiveSnapshot.
func (e *Engine) Subscribe() (<-chan LiveSnapshot, func()) {
	ch := make(chan LiveSnapshot, 4)
	e.subMu.Lock()
	e.seq++
	id := e.seq
	e.subs[id] = ch
	e.subMu.Unlock()

	return ch, func() {
		e.subMu.Lock()
		delete(e.subs, id)
		close(ch)
		e.subMu.Unlock()
	}
}

func (e *Engine) publish(snap LiveSnapshot) {
	e.mu.Lock()
	e.snap = snap
	e.mu.Unlock()

	e.subMu.Lock()
	for _, ch := range e.subs {
		select {
		case ch <- snap:
		default:
			// Drop stale frame if consumer is slow, then push latest.
			select {
			case <-ch:
			default:
			}
			select {
			case ch <- snap:
			default:
			}
		}
	}
	e.subMu.Unlock()
}

// Run polls Netdata continuously until ctx is canceled.
func (e *Engine) Run(ctx context.Context) {
	// Immediate initial poll so data is ready right away.
	e.pollOnce(ctx)

	for {
		interval := time.Duration(e.LayoutStore.Ptr().EffectiveRefreshMS()) * time.Millisecond
		if interval < 500*time.Millisecond {
			interval = 500 * time.Millisecond
		}
		timer := time.NewTimer(interval)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-e.wakeCh:
			timer.Stop()
			e.pollOnce(ctx)
		case <-timer.C:
			e.pollOnce(ctx)
		}
	}
}

type fetchReqKey struct {
	baseURL string
	apiKey  string
	chartID string
	points  int
	after   string
}

type fetchedChart struct {
	series *netdata.ChartDataSeries
	def    *netdata.ChartDef
	err    error
}

func (e *Engine) resolveNode(nf *nodes.File, nodeID string) (baseURL, apiKey string, ok bool) {
	if nf == nil {
		return "", "", false
	}
	nid := strings.TrimSpace(nodeID)
	if nid != "" {
		if n, found := nf.ByID(nid); found {
			return n.BaseURL(), n.APIKey, true
		}
	}
	if n, found := nf.First(); found {
		return n.BaseURL(), n.APIKey, true
	}
	return "", "", false
}

func widgetFetchSpec(w *layout.Widget) (points int, after string) {
	if w.Type == layout.WidgetLine {
		pts := w.LinePoints
		if pts <= 0 {
			pts = 90
		}
		if pts > 512 {
			pts = 512
		}
		win := w.TimeWindowSecs
		if win <= 0 {
			win = 180
			if pts > 120 {
				win = pts * 2
			}
		}
		if win > 86400 {
			win = 86400
		}
		return pts, "-" + strconv.Itoa(win)
	}
	// For scalar / gauge / progress / histogram, request 5 points over the last 15s
	// so slow-polling sensors (drivetemp/hwmon updating every 5-10s) never drop to null!
	return 5, "-15"
}

func (e *Engine) pollOnce(ctx context.Context) {
	lc := e.LayoutStore.Get()
	nf := e.NodesStore.Ptr()

	type widgetRef struct {
		key string
		w   *layout.Widget
		fk  fetchReqKey
	}

	var refs []widgetRef
	uniq := make(map[fetchReqKey]struct{})

	for si := range lc.Scenes {
		sc := &lc.Scenes[si]
		for wi := range sc.Widgets {
			w := &sc.Widgets[wi]
			key := layout.WidgetKey(si, wi, w)
			chartID := strings.TrimSpace(w.ChartID)
			if chartID == "" || w.Type == layout.WidgetClock {
				continue
			}
			base, apiKey, ok := e.resolveNode(nf, w.NodeID)
			if !ok || base == "" {
				continue
			}
			pts, after := widgetFetchSpec(w)
			fk := fetchReqKey{
				baseURL: base,
				apiKey:  apiKey,
				chartID: chartID,
				points:  pts,
				after:   after,
			}
			uniq[fk] = struct{}{}
			refs = append(refs, widgetRef{key: key, w: w, fk: fk})
		}
	}

	results := e.fetchBatch(ctx, uniq)
	now := time.Now().UnixMilli()
	widgetsOut := make(map[string]WidgetLiveData, len(refs))

	for _, r := range refs {
		fc := results[r.fk]
		widgetsOut[r.key] = evaluateWidget(r.key, r.w, fc, now)
	}

	e.publish(LiveSnapshot{
		Timestamp: now,
		Widgets:   widgetsOut,
	})
}

// EvaluateWidget evaluates a single (potentially unsaved) widget live for Editor preview.
func (e *Engine) EvaluateWidget(ctx context.Context, w *layout.Widget) WidgetLiveData {
	now := time.Now().UnixMilli()
	key := w.ID
	if key == "" {
		key = "draft"
	}
	chartID := strings.TrimSpace(w.ChartID)
	if chartID == "" {
		return WidgetLiveData{WidgetID: key, OK: true, UpdatedAt: now}
	}
	base, apiKey, ok := e.resolveNode(e.NodesStore.Ptr(), w.NodeID)
	if !ok || base == "" {
		return WidgetLiveData{WidgetID: key, OK: false, Error: "no netdata node configured", UpdatedAt: now}
	}
	pts, after := widgetFetchSpec(w)
	fk := fetchReqKey{baseURL: base, apiKey: apiKey, chartID: chartID, points: pts, after: after}
	res := e.fetchBatch(ctx, map[fetchReqKey]struct{}{fk: {}})
	return evaluateWidget(key, w, res[fk], now)
}

func (e *Engine) fetchBatch(ctx context.Context, uniq map[fetchReqKey]struct{}) map[fetchReqKey]fetchedChart {
	out := make(map[fetchReqKey]fetchedChart, len(uniq))
	if len(uniq) == 0 {
		return out
	}

	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, 16)

	for fk := range uniq {
		wg.Add(1)
		go func(k fetchReqKey) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			reqCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
			defer cancel()

			cl := &netdata.Client{BaseURL: k.baseURL, APIKey: k.apiKey}
			sr, err := cl.FetchChartSeries(reqCtx, k.chartID, netdata.DataOpts{
				After:  k.after,
				Points: k.points,
			})

			var def *netdata.ChartDef
			if e.CachePool != nil {
				cc := e.CachePool.For(k.baseURL, k.apiKey)
				if ch, cerr := cc.ChartByID(reqCtx, k.chartID); cerr == nil {
					def = ch
				}
			}

			if err == nil && sr != nil && def != nil {
				netdata.ApplyDimensionAliases(def, sr.Latest)
				netdata.ApplyDimensionAliases(def, sr.Series)
			}

			mu.Lock()
			out[k] = fetchedChart{series: sr, def: def, err: err}
			mu.Unlock()
		}(fk)
	}
	wg.Wait()
	return out
}

func evaluateWidget(key string, w *layout.Widget, fc fetchedChart, now int64) WidgetLiveData {
	out := WidgetLiveData{
		WidgetID:  key,
		UpdatedAt: now,
	}
	if fc.def != nil {
		out.ChartUnits = fc.def.Units
	}
	if fc.err != nil {
		out.Error = fc.err.Error()
		out.Formatted = "—"
		return out
	}
	if fc.series == nil {
		out.Error = "no data"
		out.Formatted = "—"
		return out
	}

	applyAbs := func(v float64) float64 {
		if w.AbsValues {
			return math.Abs(v)
		}
		return v
	}

	switch w.Type {
	case layout.WidgetLine:
		return evalLineWidget(out, w, fc.series, applyAbs)
	case layout.WidgetHistogram:
		return evalHistogramWidget(out, w, fc.series, applyAbs)
	default:
		return evalScalarWidget(out, w, fc.series, applyAbs)
	}
}

func evalScalarWidget(out WidgetLiveData, w *layout.Widget, sr *netdata.ChartDataSeries, applyAbs func(float64) float64) WidgetLiveData {
	var val float64
	var ok bool

	if w.CompositeDimsExpr {
		lines := metricexpr.NonEmptyExprLines(w.ValueExpr)
		if len(lines) == 0 {
			out.Error = "empty expression"
			out.Formatted = "—"
			return out
		}
		_, exprOnly := metricexpr.SplitLabeledExpr(lines[0])
		env, matched := buildScalarExprEnv(exprOnly, sr.Latest)
		if !matched {
			out.Error = "dimension not found"
			out.Formatted = "—"
			return out
		}
		v, err := metricexpr.EvalScalar(exprOnly, env)
		if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
			if err != nil {
				out.Error = err.Error()
			} else {
				out.Error = "invalid result"
			}
			out.Formatted = "—"
			return out
		}
		val = applyAbs(v)
		ok = true
	} else {
		for _, d := range w.Dimensions {
			d = strings.TrimSpace(d)
			if v, exists := sr.Latest[d]; exists && !math.IsNaN(v) && !math.IsInf(v, 0) {
				val = applyAbs(v)
				ok = true
				break
			}
		}
	}

	if !ok {
		out.Error = "dimension not found"
		out.Formatted = "—"
		return out
	}

	out.OK = true
	out.Value = &val
	out.Formatted, out.Unit = FormatValue(val, w.Unit, out.ChartUnits, w.Decimals)
	return out
}

func evalLineWidget(out WidgetLiveData, w *layout.Widget, sr *netdata.ChartDataSeries, applyAbs func(float64) float64) WidgetLiveData {
	var list []NamedSeries

	if w.CompositeDimsExpr {
		lines := metricexpr.NonEmptyExprLines(w.ValueExpr)
		for i, line := range lines {
			lbl, exprOnly := metricexpr.SplitLabeledExpr(line)
			if lbl == "" {
				if len(lines) == 1 && strings.TrimSpace(w.Label) != "" {
					lbl = strings.TrimSpace(w.Label)
				} else {
					lbl = fmt.Sprintf("S%d", i+1)
				}
			}
			ids, err := metricexpr.IdentifierNames(exprOnly)
			if err != nil || len(ids) == 0 {
				continue
			}
			sub, matched := buildSeriesExprEnv(ids, sr.Series)
			if !matched {
				continue
			}
			rawPts, err := metricexpr.EvalSeries(exprOnly, sub)
			if err != nil || len(rawPts) == 0 {
				continue
			}
			list = append(list, buildNamedSeries(lbl, rawPts, w, out.ChartUnits, applyAbs))
		}
	} else {
		dims := w.Dimensions
		if len(dims) == 0 {
			for k := range sr.Series {
				dims = append(dims, k)
				break
			}
		}
		for _, d := range dims {
			d = strings.TrimSpace(d)
			if d == "" {
				continue
			}
			rawPts, ok := sr.Series[d]
			if !ok || len(rawPts) == 0 {
				continue
			}
			list = append(list, buildNamedSeries(d, rawPts, w, out.ChartUnits, applyAbs))
		}
	}

	if len(list) == 0 {
		out.Error = "no series data"
		out.Formatted = "—"
		return out
	}

	out.OK = true
	out.Series = list
	if list[0].Latest != nil {
		v := *list[0].Latest
		out.Value = &v
		out.Formatted, out.Unit = FormatValue(v, w.Unit, out.ChartUnits, w.Decimals)
	}
	return out
}

func buildNamedSeries(name string, raw []float64, w *layout.Widget, chartUnits string, applyAbs func(float64) float64) NamedSeries {
	pts := make([]*float64, len(raw))
	var latest *float64
	for i, v := range raw {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			pts[i] = nil
			continue
		}
		av := applyAbs(v)
		val := av
		pts[i] = &val
		latest = &val
	}
	formatted := "—"
	if latest != nil {
		formatted, _ = FormatValue(*latest, w.Unit, chartUnits, w.Decimals)
	}
	return NamedSeries{
		Name:      name,
		Points:    pts,
		Latest:    latest,
		Formatted: formatted,
	}
}

func evalHistogramWidget(out WidgetLiveData, w *layout.Widget, sr *netdata.ChartDataSeries, applyAbs func(float64) float64) WidgetLiveData {
	var bars []NamedValue

	if w.CompositeDimsExpr {
		lines := metricexpr.NonEmptyExprLines(w.ValueExpr)
		for i, line := range lines {
			lbl, exprOnly := metricexpr.SplitLabeledExpr(line)
			if lbl == "" {
				lbl = fmt.Sprintf("#%d", i+1)
			}
			env, matched := buildScalarExprEnv(exprOnly, sr.Latest)
			if !matched {
				continue
			}
			v, err := metricexpr.EvalScalar(exprOnly, env)
			if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
				continue
			}
			av := applyAbs(v)
			f, u := FormatValue(av, w.Unit, out.ChartUnits, w.Decimals)
			if out.Unit == "" {
				out.Unit = u
			}
			bars = append(bars, NamedValue{Name: lbl, Value: av, Formatted: f})
		}
	} else {
		for _, d := range w.Dimensions {
			d = strings.TrimSpace(d)
			if d == "" {
				continue
			}
			v, ok := sr.Latest[d]
			if !ok || math.IsNaN(v) || math.IsInf(v, 0) {
				continue
			}
			av := applyAbs(v)
			f, u := FormatValue(av, w.Unit, out.ChartUnits, w.Decimals)
			if out.Unit == "" {
				out.Unit = u
			}
			bars = append(bars, NamedValue{Name: d, Value: av, Formatted: f})
		}
	}

	if len(bars) == 0 {
		out.Error = "no bar data"
		out.Formatted = "—"
		return out
	}

	out.OK = true
	out.Bars = bars
	v0 := bars[0].Value
	out.Value = &v0
	out.Formatted = bars[0].Formatted
	return out
}

// buildScalarExprEnv populates all referenced identifiers so optional missing Netdata dimensions
// (e.g. guest_nice on non-VM kernels) default to 0.0 instead of failing with nil arithmetic,
// while still returning matched=false if none of the referenced dimensions exist.
func buildScalarExprEnv(exprStr string, latest map[string]float64) (map[string]float64, bool) {
	ids, err := metricexpr.IdentifierNames(exprStr)
	if err != nil || len(ids) == 0 {
		return latest, len(latest) > 0
	}
	env := make(map[string]float64, len(ids))
	matched := false
	for _, id := range ids {
		if v, ok := latest[id]; ok && !math.IsNaN(v) && !math.IsInf(v, 0) {
			env[id] = v
			matched = true
		} else {
			env[id] = 0
		}
	}
	return env, matched
}

func buildSeriesExprEnv(ids []string, series map[string][]float64) (map[string][]float64, bool) {
	sub := make(map[string][]float64, len(ids))
	refLen := 0
	for _, id := range ids {
		if pts, ok := series[id]; ok && len(pts) > 0 {
			sub[id] = pts
			if refLen == 0 || len(pts) < refLen {
				refLen = len(pts)
			}
		}
	}
	if len(sub) == 0 || refLen == 0 {
		return nil, false
	}
	// Zero-fill optional missing dimensions to match refLen so expressions stay valid across heterogeneous hosts.
	var zeros []float64
	for _, id := range ids {
		if _, ok := sub[id]; !ok {
			if zeros == nil {
				zeros = make([]float64, refLen)
			}
			sub[id] = zeros
		}
	}
	return sub, true
}
