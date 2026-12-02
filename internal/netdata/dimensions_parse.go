package netdata

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
)

func toFloat64(v any) (float64, bool) {
	if v == nil {
		return 0, false
	}
	switch t := v.(type) {
	case float64:
		if math.IsNaN(t) || math.IsInf(t, 0) {
			return 0, false
		}
		return t, true
	case float32:
		f := float64(t)
		if math.IsNaN(f) || math.IsInf(f, 0) {
			return 0, false
		}
		return f, true
	case int:
		return float64(t), true
	case int64:
		return float64(t), true
	case uint64:
		return float64(t), true
	case json.Number:
		f, err := t.Float64()
		if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
			return 0, false
		}
		return f, true
	case string:
		f, err := strconv.ParseFloat(t, 64)
		if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
			return 0, false
		}
		return f, true
	default:
		return 0, false
	}
}

func isChronological(rows []any) bool {
	if len(rows) < 2 {
		return true
	}
	firstRow, ok1 := rows[0].([]any)
	lastRow, ok2 := rows[len(rows)-1].([]any)
	if !ok1 || !ok2 || len(firstRow) == 0 || len(lastRow) == 0 {
		return true
	}
	t0, okT0 := toFloat64(firstRow[0])
	t1, okT1 := toFloat64(lastRow[0])
	if !okT0 || !okT1 {
		return true
	}
	return t1 >= t0
}

// ParseDataLabelsValues extracts the latest non-null value for each dimension column.
// Automatically detects timestamp ordering (chronological or reverse-chronological).
func ParseDataLabelsValues(payload map[string]any) (map[string]float64, error) {
	labelsRaw, ok := payload["labels"]
	if !ok {
		return nil, fmt.Errorf("missing labels")
	}
	labels, ok := toStringSlice(labelsRaw)
	if !ok || len(labels) < 2 {
		return nil, fmt.Errorf("invalid labels")
	}
	dataRaw, ok := payload["data"]
	if !ok {
		return nil, fmt.Errorf("missing data")
	}
	rows, ok := dataRaw.([]any)
	if !ok || len(rows) == 0 {
		return nil, fmt.Errorf("invalid data rows")
	}

	cols := make(map[string]float64, len(labels)-1)
	chrono := isChronological(rows)

	// Scan from newest row toward oldest so slow-polling sensors still return their latest valid value.
	for step := 0; step < len(rows) && len(cols) < len(labels)-1; step++ {
		idx := len(rows) - 1 - step
		if !chrono {
			idx = step
		}
		rowArr, ok := rows[idx].([]any)
		if !ok {
			continue
		}
		for i := 1; i < len(labels) && i < len(rowArr); i++ {
			name := labels[i]
			if _, already := cols[name]; already {
				continue
			}
			if f, ok := toFloat64(rowArr[i]); ok {
				cols[name] = f
			}
		}
	}
	return cols, nil
}

// ParseDataTimeSeries parses Netdata /api/v1/data into strictly chronological, index-aligned series.
// Null cells are preserved as math.NaN() so multi-dimension series stay aligned by timestamp.
func ParseDataTimeSeries(payload map[string]any) (*ChartDataSeries, error) {
	labelsRaw, ok := payload["labels"]
	if !ok {
		return nil, fmt.Errorf("missing labels")
	}
	labels, ok := toStringSlice(labelsRaw)
	if !ok || len(labels) < 2 {
		return nil, fmt.Errorf("invalid labels")
	}
	dataRaw, ok := payload["data"]
	if !ok {
		return nil, fmt.Errorf("missing data")
	}
	rows, ok := dataRaw.([]any)
	if !ok || len(rows) == 0 {
		return nil, fmt.Errorf("invalid data rows")
	}

	chrono := isChronological(rows)
	n := len(rows)
	timestamps := make([]int64, 0, n)
	series := make(map[string][]float64, len(labels)-1)
	for i := 1; i < len(labels); i++ {
		series[labels[i]] = make([]float64, 0, n)
	}
	latest := make(map[string]float64, len(labels)-1)

	for step := 0; step < n; step++ {
		idx := step
		if !chrono {
			idx = n - 1 - step
		}
		rowArr, ok := rows[idx].([]any)
		if !ok || len(rowArr) == 0 {
			continue
		}
		ts, _ := toFloat64(rowArr[0])
		timestamps = append(timestamps, int64(ts))
		for i := 1; i < len(labels); i++ {
			name := labels[i]
			if i < len(rowArr) {
				if f, ok := toFloat64(rowArr[i]); ok {
					series[name] = append(series[name], f)
					latest[name] = f
					continue
				}
			}
			series[name] = append(series[name], math.NaN())
		}
	}

	return &ChartDataSeries{
		Labels:     labels,
		Timestamps: timestamps,
		Series:     series,
		Latest:     latest,
	}, nil
}

func toStringSlice(v any) ([]string, bool) {
	a, ok := v.([]any)
	if !ok {
		return nil, false
	}
	out := make([]string, 0, len(a))
	for _, x := range a {
		out = append(out, fmt.Sprint(x))
	}
	return out, true
}
