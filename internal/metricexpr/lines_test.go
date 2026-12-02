package metricexpr

import "testing"

func TestNonEmptyExprLines(t *testing.T) {
	got := NonEmptyExprLines("\n  a + b \n\n  Label: c * 2 \n")
	if len(got) != 2 || got[0] != "a + b" || got[1] != "Label: c * 2" {
		t.Fatalf("unexpected lines: %v", got)
	}
}
