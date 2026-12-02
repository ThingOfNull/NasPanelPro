package telemetry

import "testing"

func TestFormatValueUnits(t *testing.T) {
	cases := []struct {
		v          float64
		widgetUnit string
		chartUnits string
		want       string
	}{
		{37.45, "percent", "percentage", "37.5%"},
		{26554.6, "auto", "MiB", "25.93 GiB"},
		{106166.4, "auto", "KiB/s", "103.7 MiB/s"},
		{885605.5, "auto", "kilobits/s", "885.6 Mbps"},
		{65.875, "auto", "degrees Celsius", "65.9 °C"},
		{24.16, "auto", "Watts", "24.2 W"},
		{2362.3, "auto", "rotations per minute", "2362 RPM"},
		{1580274, "auto", "seconds", "18d 6h"},
		{8.46, "auto", "load", "8.46"},
		{4480, "auto", "MHz", "4.48 GHz"},
	}

	for _, tc := range cases {
		got, _ := FormatValue(tc.v, tc.widgetUnit, tc.chartUnits, nil)
		if got != tc.want {
			t.Errorf("FormatValue(%v, %q, %q) = %q, want %q", tc.v, tc.widgetUnit, tc.chartUnits, got, tc.want)
		}
	}
}

func TestBuildScalarExprEnvPartialOptionalDims(t *testing.T) {
	env, ok := buildScalarExprEnv("user + system + guest_nice", map[string]float64{
		"user":   12.5,
		"system": 7.5,
	})
	if !ok {
		t.Fatal("expected matched=true when at least one dimension exists")
	}
	if env["guest_nice"] != 0 || env["user"] != 12.5 || env["system"] != 7.5 {
		t.Fatalf("unexpected env: %v", env)
	}

	_, ok2 := buildScalarExprEnv("nonexistent_a + nonexistent_b", map[string]float64{"user": 10})
	if ok2 {
		t.Fatal("expected matched=false when zero referenced dimensions exist")
	}
}
