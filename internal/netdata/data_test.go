package netdata

import (
	"math"
	"testing"
)

func TestParseDataChronologicalAndReverse(t *testing.T) {
	// Reverse chronological (Netdata default without options=flip): row 0 is newest (ts=200), row 1 is oldest (ts=100)
	revPayload := map[string]any{
		"labels": []any{"time", "user", "system"},
		"data": []any{
			[]any{200.0, nil, 15.0},
			[]any{150.0, 22.5, 12.0},
			[]any{100.0, 10.0, 5.0},
		},
	}

	latest, err := ParseDataLabelsValues(revPayload)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if latest["system"] != 15.0 {
		t.Fatalf("system latest = %v, want 15.0", latest["system"])
	}
	// user is null on newest row (200), should fall back to row 150 (22.5)
	if latest["user"] != 22.5 {
		t.Fatalf("user latest = %v, want 22.5", latest["user"])
	}

	ts, err := ParseDataTimeSeries(revPayload)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	// Output must be chronological: 100, 150, 200
	if len(ts.Timestamps) != 3 || ts.Timestamps[0] != 100 || ts.Timestamps[2] != 200 {
		t.Fatalf("timestamps not chronological: %v", ts.Timestamps)
	}
	if len(ts.Series["user"]) != 3 || ts.Series["user"][0] != 10.0 || ts.Series["user"][1] != 22.5 || !math.IsNaN(ts.Series["user"][2]) {
		t.Fatalf("unexpected user series: %v", ts.Series["user"])
	}
	if ts.Latest["user"] != 22.5 || ts.Latest["system"] != 15.0 {
		t.Fatalf("unexpected latest: %v", ts.Latest)
	}
}

func TestApplyDimensionAliases(t *testing.T) {
	ch := &ChartDef{
		ID: "system.net",
		Dimensions: map[string]DimensionEntry{
			"InOctets":  {"name": "received"},
			"OutOctets": {"name": "sent"},
		},
	}
	m := map[string]float64{"received": 1200, "sent": -400}
	ApplyDimensionAliases(ch, m)
	if m["InOctets"] != 1200 || m["OutOctets"] != -400 {
		t.Fatalf("aliases not applied: %v", m)
	}
}
