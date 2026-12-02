package layout

import "testing"

func TestDefaultLayoutValid(t *testing.T) {
	def := DefaultLayout()
	if err := def.Validate(); err != nil {
		t.Fatalf("DefaultLayout failed validation: %v", err)
	}
}

func TestValidateMultiDimLineAndHistogram(t *testing.T) {
	lc := LayoutConfig{
		Version:      2,
		ScreenWidth:  1280,
		ScreenHeight: 480,
		Scenes: []Scene{{
			ID: "s1",
			Widgets: []Widget{
				{Type: WidgetLine, X: 0, Y: 0, W: 400, H: 200, ChartID: "system.cpu", Dimensions: []string{"user", "system", "iowait"}},
				{Type: WidgetHistogram, X: 400, Y: 0, W: 400, H: 200, ChartID: "system.ram", Dimensions: []string{"used", "cached", "free"}},
				{Type: WidgetClock, X: 800, Y: 0, W: 200, H: 50},
				{Type: WidgetGauge, X: 0, Y: 200, W: 200, H: 200, ChartID: "system.cpu", CompositeDimsExpr: true, ValueExpr: "user + system", GaugeArcDegrees: 360},
			},
		}},
	}
	if err := lc.Validate(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestValidateRejectsInvalidWidgets(t *testing.T) {
	cases := []Widget{
		{Type: WidgetGauge, X: 0, Y: 0, W: 100, H: 100, ChartID: "system.cpu", Dimensions: []string{"user", "system"}},
		{Type: WidgetGauge, X: 0, Y: 0, W: 100, H: 100, ChartID: "system.cpu", Dimensions: []string{"user"}, CompositeDimsExpr: true, ValueExpr: "user"},
		{Type: WidgetLine, X: 0, Y: 0, W: 100, H: 100, ChartID: "system.cpu"},
		{Type: WidgetGauge, X: 0, Y: 0, W: 100, H: 100, ChartID: "system.cpu", Dimensions: []string{"user"}, GaugeArcDegrees: 90},
	}
	for i, w := range cases {
		lc := LayoutConfig{
			Scenes: []Scene{{ID: "s1", Widgets: []Widget{w}}},
		}
		if err := lc.Validate(); err == nil {
			t.Errorf("case %d: expected validation error, got nil", i)
		}
	}
}
