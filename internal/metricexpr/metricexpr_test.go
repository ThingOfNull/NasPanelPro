package metricexpr

import (
	"math"
	"testing"
)

func TestEvalScalarWithHelpers(t *testing.T) {
	v, err := EvalScalar("abs(sent) + received", map[string]float64{"sent": -40.5, "received": 100.5})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if math.Abs(v-141.0) > 1e-6 {
		t.Fatalf("got %v, want 141", v)
	}

	v2, err := EvalScalar("clamp(used / total * 100, 0, 100)", map[string]float64{"used": 32, "total": 64})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if math.Abs(v2-50.0) > 1e-6 {
		t.Fatalf("got %v, want 50", v2)
	}
}

func TestIdentifierNamesExcludesHelpers(t *testing.T) {
	ids, err := IdentifierNames("abs(writes) + max(reads, 0)")
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if len(ids) != 2 || ids[0] != "reads" || ids[1] != "writes" {
		t.Fatalf("got %v, want [reads writes]", ids)
	}
}

func TestSplitLabeledExpr(t *testing.T) {
	lbl, ex := SplitLabeledExpr("RX MB/s: abs(received) / 8000")
	if lbl != "RX MB/s" || ex != "abs(received) / 8000" {
		t.Fatalf("got (%q, %q)", lbl, ex)
	}
	lbl2, ex2 := SplitLabeledExpr("a > 0 ? a : b")
	if lbl2 != "" || ex2 != "a > 0 ? a : b" {
		t.Fatalf("ternary misparsed: (%q, %q)", lbl2, ex2)
	}
}

func TestEvalSeriesNaNHandling(t *testing.T) {
	out, err := EvalSeries("a + b", map[string][]float64{
		"a": {1, math.NaN(), 3},
		"b": {10, 20, 30},
	})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if len(out) != 3 || out[0] != 11 || !math.IsNaN(out[1]) || out[2] != 33 {
		t.Fatalf("unexpected series: %v", out)
	}
}
