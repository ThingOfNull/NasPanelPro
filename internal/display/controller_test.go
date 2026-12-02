package display

import (
	"testing"
	"time"

	"naspanel/internal/layout"
)

func TestComputeEffectiveBrightnessNightMode(t *testing.T) {
	lc := layout.LayoutConfig{
		Brightness: 90,
		NightMode: &layout.NightModeConfig{
			Enabled:    true,
			StartHour:  23,
			EndHour:    7,
			Brightness: 25,
		},
	}

	at := func(hour int) time.Time {
		return time.Date(2026, 6, 15, hour, 30, 0, 0, time.UTC)
	}

	// Overnight wrap: 23:30 and 03:30 are night; 07:30 and 14:30 are day.
	if b, night := computeEffectiveBrightness(lc, at(23)); !night || b != 25 {
		t.Fatalf("23:30 expected night=true b=25, got night=%v b=%d", night, b)
	}
	if b, night := computeEffectiveBrightness(lc, at(3)); !night || b != 25 {
		t.Fatalf("03:30 expected night=true b=25, got night=%v b=%d", night, b)
	}
	if b, night := computeEffectiveBrightness(lc, at(7)); night || b != 90 {
		t.Fatalf("07:30 expected night=false b=90, got night=%v b=%d", night, b)
	}
	if b, night := computeEffectiveBrightness(lc, at(14)); night || b != 90 {
		t.Fatalf("14:30 expected night=false b=90, got night=%v b=%d", night, b)
	}

	// Same-day range: 01:00 -> 06:00
	lc.NightMode.StartHour = 1
	lc.NightMode.EndHour = 6
	if b, night := computeEffectiveBrightness(lc, at(2)); !night || b != 25 {
		t.Fatalf("02:30 expected night=true b=25, got night=%v b=%d", night, b)
	}
	if b, night := computeEffectiveBrightness(lc, at(23)); night || b != 90 {
		t.Fatalf("23:30 expected night=false b=90, got night=%v b=%d", night, b)
	}

	// Clamp night brightness floor to 10
	lc.NightMode.Brightness = 2
	if b, night := computeEffectiveBrightness(lc, at(2)); !night || b != 10 {
		t.Fatalf("expected floor clamp 10, got night=%v b=%d", night, b)
	}
}

func TestControllerSceneWrapAndShrinkClamp(t *testing.T) {
	ls := &layout.Store{}
	lc := layout.DefaultLayout()
	// Ensure 3 scenes
	lc.Scenes = []layout.Scene{
		{ID: "s0", Name: "Zero"},
		{ID: "s1", Name: "One"},
		{ID: "s2", Name: "Two"},
	}
	ls.Put(lc)

	c := NewController(ls, nil, false, 0)
	if c.ActiveSceneIndex() != 0 {
		t.Fatalf("initial scene expected 0, got %d", c.ActiveSceneIndex())
	}

	c.PrevScene()
	if c.ActiveSceneIndex() != 2 {
		t.Fatalf("PrevScene from 0 expected wrap to 2, got %d", c.ActiveSceneIndex())
	}

	c.NextScene()
	if c.ActiveSceneIndex() != 0 {
		t.Fatalf("NextScene from 2 expected wrap to 0, got %d", c.ActiveSceneIndex())
	}

	c.SetScene(-4)
	if c.ActiveSceneIndex() != 2 {
		t.Fatalf("SetScene(-4) on 3 scenes expected 2, got %d", c.ActiveSceneIndex())
	}

	// Shrinking scenes while on index 2 must clamp cleanly to 0
	lc.Scenes = lc.Scenes[:1]
	ls.Put(lc)
	c.ApplyLayout(lc)
	if c.ActiveSceneIndex() != 0 {
		t.Fatalf("ApplyLayout after shrink expected clamp to 0, got %d", c.ActiveSceneIndex())
	}
	st := c.State()
	if st.SceneCount != 1 || st.SceneID != "s0" {
		t.Fatalf("unexpected state after shrink: %+v", st)
	}
}
