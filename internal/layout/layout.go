// Package layout defines the shared dashboard layout schema for the renderer, API, and WebUI.
package layout

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"

	"naspanel/internal/core"
	"naspanel/internal/metricexpr"
)

// LayoutSettings mirrors legacy nested settings blocks for backwards compatibility.
type LayoutSettings struct {
	Width    int `json:"width"`
	Height   int `json:"height"`
	Rotation int `json:"rotation"`
}

// NightModeConfig dims the physical display during scheduled night hours.
type NightModeConfig struct {
	Enabled    bool `json:"enabled"`
	StartHour  int  `json:"start_hour"` // 0-23, default 23
	EndHour    int  `json:"end_hour"`   // 0-23, default 7
	Brightness int  `json:"brightness"` // 5-100, default 30
}

// LayoutConfig is the root configuration persisted to configs/layout.json.
type LayoutConfig struct {
	Version            int              `json:"version"`
	ScreenWidth        int              `json:"screen_width"`
	ScreenHeight       int              `json:"screen_height"`
	SwitchIntervalSecs float64          `json:"switch_interval_secs"`
	Scenes             []Scene          `json:"scenes"`
	Settings           *LayoutSettings  `json:"settings,omitempty"`
	LayoutRotation     int              `json:"layout_rotation"`
	AutoRotate         *bool            `json:"auto_rotate,omitempty"`
	Theme              string           `json:"theme,omitempty"`       // obsidian | midnight | emerald | amber | oled
	Brightness         int              `json:"brightness,omitempty"`  // 10-100, 0 means 100
	NightMode          *NightModeConfig `json:"night_mode,omitempty"`
	RefreshMS          int              `json:"refresh_ms,omitempty"`  // 250-10000, default 1000
	Transition         string           `json:"transition,omitempty"`  // fade | none
}

// Scene represents a single screen in the rotation carousel.
type Scene struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Duration float64  `json:"duration,omitempty"` // seconds; >0 overrides global switch_interval_secs
	Widgets  []Widget `json:"widgets"`
}

// WidgetDataRef is kept for backwards compatibility with older layouts.
type WidgetDataRef struct {
	Node  string `json:"node"`
	Chart string `json:"chart"`
	Dim   string `json:"dim"`
}

// WidgetType identifies a dashboard widget visualization.
type WidgetType string

const (
	WidgetText      WidgetType = "text"
	WidgetClock     WidgetType = "clock"
	WidgetGauge     WidgetType = "gauge"
	WidgetLine      WidgetType = "line"
	WidgetProgress  WidgetType = "progress"
	WidgetHistogram WidgetType = "histogram"
)

// Widget defines a single panel component.
type Widget struct {
	ID                string         `json:"id,omitempty"`
	Type              WidgetType     `json:"type"`
	X                 float64        `json:"x"`
	Y                 float64        `json:"y"`
	W                 float64        `json:"w"`
	H                 float64        `json:"h"`
	ChartID           string         `json:"chart_id,omitempty"`
	Dimensions        []string       `json:"dimensions,omitempty"`
	ValueExpr         string         `json:"value_expr,omitempty"`
	CompositeDimsExpr bool           `json:"composite_dims_expr,omitempty"`
	Label             string         `json:"label,omitempty"`
	Subtitle          string         `json:"subtitle,omitempty"`
	Format            string         `json:"format,omitempty"`
	Unit              string         `json:"unit,omitempty"` // auto | percent | bytes | kib | mib | gib | bps | kbps | kibps | mibps | celsius | watts | mhz | rpm | duration | none
	Decimals          *int           `json:"decimals,omitempty"`
	Min               *float64       `json:"min,omitempty"`
	Max               *float64       `json:"max,omitempty"`
	AbsValues         bool           `json:"abs_values,omitempty"`
	GaugeArcDegrees   int            `json:"gauge_arc_degrees,omitempty"` // 180 | 270 | 360
	Vertical          bool           `json:"vertical,omitempty"`
	WarnThreshold     float64        `json:"warn_threshold,omitempty"`
	CriticalThreshold float64        `json:"critical_threshold,omitempty"`
	LinePoints        int            `json:"line_points,omitempty"`
	TimeWindowSecs    int            `json:"time_window_secs,omitempty"`
	ShowBorder        bool           `json:"show_border,omitempty"`
	ShowYAxis         bool           `json:"show_y_axis,omitempty"`
	ShowLegend        bool           `json:"show_legend,omitempty"`
	ShowGrid          *bool          `json:"show_grid,omitempty"`
	Smooth            *bool          `json:"smooth,omitempty"`
	HideLabel         bool           `json:"hide_label,omitempty"`
	CardStyle         string         `json:"card_style,omitempty"` // glass | solid | minimal | transparent
	NodeID            string         `json:"node_id,omitempty"`
	Data              *WidgetDataRef `json:"data,omitempty"`
	Color             string         `json:"color,omitempty"`
	FontSize          float64        `json:"font_size,omitempty"`
	RotationDeg       float64        `json:"rotation,omitempty"`
}

// NormalizeBindings merges legacy widget.data fields into node_id / chart_id / dimensions.
func (w *Widget) NormalizeBindings() {
	if w == nil || w.Data == nil {
		return
	}
	if strings.TrimSpace(w.Data.Node) != "" && strings.TrimSpace(w.NodeID) == "" {
		w.NodeID = strings.TrimSpace(w.Data.Node)
	}
	if strings.TrimSpace(w.Data.Chart) != "" && strings.TrimSpace(w.ChartID) == "" {
		w.ChartID = strings.TrimSpace(w.Data.Chart)
	}
	if strings.TrimSpace(w.Data.Dim) != "" && len(w.Dimensions) == 0 && !w.CompositeDimsExpr {
		w.Dimensions = []string{strings.TrimSpace(w.Data.Dim)}
	}
}

func (c *LayoutConfig) applySettingsBlock() {
	if c == nil || c.Settings == nil {
		return
	}
	if c.Settings.Width > 0 {
		c.ScreenWidth = c.Settings.Width
	}
	if c.Settings.Height > 0 {
		c.ScreenHeight = c.Settings.Height
	}
	if c.Settings.Rotation != 0 {
		c.LayoutRotation = c.Settings.Rotation
	}
}

func boolPtr(v bool) *bool       { return &v }
func floatPtr(v float64) *float64 { return &v }
func intPtr(v int) *int          { return &v }

// EffectiveAutoRotate returns whether automatic portrait-to-landscape rotation is active.
func (c *LayoutConfig) EffectiveAutoRotate() bool {
	if c == nil || c.AutoRotate == nil {
		return true
	}
	return *c.AutoRotate
}

// EffectiveBrightness returns normalized brightness in [10, 100].
func (c *LayoutConfig) EffectiveBrightness() int {
	if c == nil || c.Brightness <= 0 {
		return 100
	}
	if c.Brightness < 10 {
		return 10
	}
	if c.Brightness > 100 {
		return 100
	}
	return c.Brightness
}

// EffectiveRefreshMS returns polling/capture interval in milliseconds.
func (c *LayoutConfig) EffectiveRefreshMS() int {
	if c == nil || c.RefreshMS <= 0 {
		return 1000
	}
	if c.RefreshMS < 250 {
		return 250
	}
	if c.RefreshMS > 10000 {
		return 10000
	}
	return c.RefreshMS
}

// DefaultLayout builds a modern 1280x480 multi-scene NAS dashboard using universal Netdata charts.
func DefaultLayout() LayoutConfig {
	return LayoutConfig{
		Version:            2,
		ScreenWidth:        1280,
		ScreenHeight:       480,
		SwitchIntervalSecs: 12,
		LayoutRotation:     0,
		AutoRotate:         boolPtr(true),
		Theme:              "obsidian",
		Brightness:         100,
		RefreshMS:          1000,
		Transition:         "fade",
		NightMode: &NightModeConfig{
			Enabled:    false,
			StartHour:  23,
			EndHour:    7,
			Brightness: 30,
		},
		Scenes: []Scene{
			{
				ID:       "overview",
				Name:     "系统总览",
				Duration: 12,
				Widgets: []Widget{
					{
						ID:        "hdr-brand",
						Type:      WidgetText,
						X:         16, Y: 12, W: 360, H: 48,
						Label:     "NAS PANEL PRO",
						Subtitle:  "SYSTEM TELEMETRY",
						Color:     "#38bdf8",
						FontSize:  20,
						CardStyle: "transparent",
						HideLabel: true,
					},
					{
						ID:         "hdr-uptime",
						Type:       WidgetText,
						X:          400, Y: 12, W: 220, H: 48,
						Label:      "运行时间",
						ChartID:    "system.uptime",
						Dimensions: []string{"uptime"},
						Unit:       "duration",
						Color:      "#34d399",
						FontSize:   18,
						CardStyle:  "minimal",
					},
					{
						ID:         "hdr-load",
						Type:       WidgetText,
						X:          636, Y: 12, W: 180, H: 48,
						Label:      "系统负载 1m",
						ChartID:    "system.load",
						Dimensions: []string{"load1"},
						Unit:       "none",
						Decimals:   intPtr(2),
						Color:      "#a78bfa",
						FontSize:   18,
						CardStyle:  "minimal",
					},
					{
						ID:        "hdr-clock",
						Type:      WidgetClock,
						X:         960, Y: 12, W: 304, H: 48,
						Color:     "#f8fafc",
						CardStyle: "minimal",
						HideLabel: true,
					},
					{
						ID:                "cpu-gauge",
						Type:              WidgetGauge,
						X:                 16, Y: 72, W: 248, H: 252,
						Label:             "CPU 占用",
						Subtitle:          "总利用率",
						ChartID:           "system.cpu",
						CompositeDimsExpr: true,
						ValueExpr:         "user + system + iowait + softirq + irq + nice",
						Unit:              "percent",
						Min:               floatPtr(0),
						Max:               floatPtr(100),
						GaugeArcDegrees:   270,
						Color:             "#38bdf8",
						WarnThreshold:     70,
						CriticalThreshold: 90,
						ShowBorder:        true,
					},
					{
						ID:                "ram-gauge",
						Type:              WidgetGauge,
						X:                 280, Y: 72, W: 248, H: 252,
						Label:             "内存使用",
						Subtitle:          "活跃占比",
						ChartID:           "system.ram",
						CompositeDimsExpr: true,
						ValueExpr:         "used / (free + used + cached + buffers) * 100",
						Unit:              "percent",
						Min:               floatPtr(0),
						Max:               floatPtr(100),
						GaugeArcDegrees:   270,
						Color:             "#a78bfa",
						WarnThreshold:     75,
						CriticalThreshold: 90,
						ShowBorder:        true,
					},
					{
						ID:                "cpu-history",
						Type:              WidgetLine,
						X:                 544, Y: 72, W: 720, H: 188,
						Label:             "CPU 实时曲线",
						ChartID:           "system.cpu",
						Dimensions:        []string{"user", "system", "iowait"},
						Unit:              "percent",
						Min:               floatPtr(0),
						Max:               floatPtr(100),
						LinePoints:        90,
						TimeWindowSecs:    180,
						ShowYAxis:         true,
						ShowLegend:        true,
						ShowGrid:          boolPtr(true),
						Smooth:            boolPtr(true),
						ShowBorder:        true,
					},
					{
						ID:             "net-history",
						Type:           WidgetLine,
						X:              544, Y: 272, W: 720, H: 192,
						Label:          "网络吞吐",
						ChartID:        "system.net",
						Dimensions:     []string{"received", "sent"},
						Unit:           "auto",
						AbsValues:      true,
						LinePoints:     90,
						TimeWindowSecs: 180,
						ShowYAxis:      true,
						ShowLegend:     true,
						ShowGrid:       boolPtr(true),
						Smooth:         boolPtr(true),
						Color:          "#34d399",
						ShowBorder:     true,
					},
					{
						ID:                "ram-used-bar",
						Type:              WidgetProgress,
						X:                 16, Y: 336, W: 512, H: 60,
						Label:             "已用内存 (MiB)",
						ChartID:           "system.ram",
						CompositeDimsExpr: true,
						ValueExpr:         "used / (free + used + cached + buffers) * 100",
						Unit:              "percent",
						Min:               floatPtr(0),
						Max:               floatPtr(100),
						Color:             "#a78bfa",
						WarnThreshold:     75,
						CriticalThreshold: 90,
						ShowBorder:        true,
					},
					{
						ID:                "io-stat",
						Type:              WidgetText,
						X:                 16, Y: 408, W: 512, H: 56,
						Label:             "磁盘总吞吐",
						ChartID:           "system.io",
						CompositeDimsExpr: true,
						ValueExpr:         "abs(reads) + abs(writes)",
						Unit:              "kibps",
						Color:             "#fb923c",
						FontSize:          22,
						ShowBorder:        true,
					},
				},
			},
			{
				ID:       "storage-io",
				Name:     "存储与负载",
				Duration: 12,
				Widgets: []Widget{
					{
						ID:        "s2-brand",
						Type:      WidgetText,
						X:         16, Y: 12, W: 400, H: 48,
						Label:     "STORAGE & LOAD",
						Subtitle:  "I/O · MEMORY · LOAD AVERAGE",
						Color:     "#fb923c",
						FontSize:  20,
						CardStyle: "transparent",
						HideLabel: true,
					},
					{
						ID:        "s2-clock",
						Type:      WidgetClock,
						X:         960, Y: 12, W: 304, H: 48,
						Color:     "#f8fafc",
						CardStyle: "minimal",
						HideLabel: true,
					},
					{
						ID:             "s2-io-line",
						Type:           WidgetLine,
						X:              16, Y: 72, W: 760, H: 392,
						Label:          "磁盘读写带宽",
						ChartID:        "system.io",
						Dimensions:     []string{"reads", "writes"},
						Unit:           "kibps",
						AbsValues:      true,
						LinePoints:     90,
						TimeWindowSecs: 180,
						ShowYAxis:      true,
						ShowLegend:     true,
						ShowGrid:       boolPtr(true),
						Smooth:         boolPtr(true),
						Color:          "#fb923c",
						ShowBorder:     true,
					},
					{
						ID:         "s2-ram-hist",
						Type:       WidgetHistogram,
						X:          792, Y: 72, W: 472, H: 192,
						Label:      "内存分布",
						ChartID:    "system.ram",
						Dimensions: []string{"used", "cached", "free"},
						Unit:       "mib",
						ShowBorder: true,
					},
					{
						ID:         "s2-load-hist",
						Type:       WidgetHistogram,
						X:          792, Y: 276, W: 472, H: 188,
						Label:      "系统负载 (1m / 5m / 15m)",
						ChartID:    "system.load",
						Dimensions: []string{"load1", "load5", "load15"},
						Unit:       "none",
						ShowBorder: true,
					},
				},
			},
		},
	}
}

// Validate normalizes defaults and validates layout integrity.
func (c *LayoutConfig) Validate() error {
	if c == nil {
		return errors.New("nil layout")
	}
	if c.Version < 1 {
		c.Version = 2
	}
	if c.ScreenWidth <= 0 {
		c.ScreenWidth = 1280
	}
	if c.ScreenHeight <= 0 {
		c.ScreenHeight = 480
	}
	if c.SwitchIntervalSecs <= 0 {
		c.SwitchIntervalSecs = 12
	}
	if len(c.Scenes) == 0 {
		return errors.New("no scenes")
	}
	c.applySettingsBlock()
	c.LayoutRotation = core.NormalizeRotationDegrees(c.LayoutRotation)
	if strings.TrimSpace(c.Theme) == "" {
		c.Theme = "obsidian"
	}
	if c.Brightness < 0 {
		c.Brightness = 100
	} else if c.Brightness > 100 {
		c.Brightness = 100
	}
	if c.Transition == "" {
		c.Transition = "fade"
	}
	for si := range c.Scenes {
		sc := &c.Scenes[si]
		if strings.TrimSpace(sc.ID) == "" {
			return fmt.Errorf("scene[%d]: empty id", si)
		}
		if sc.Duration < 0 {
			return fmt.Errorf("scene %q: duration cannot be negative", sc.ID)
		}
		for wi := range sc.Widgets {
			sc.Widgets[wi].NormalizeBindings()
			if err := validateWidget(&sc.Widgets[wi]); err != nil {
				return fmt.Errorf("scene %q widget[%d]: %w", sc.ID, wi, err)
			}
		}
	}
	return nil
}

func widgetHasDimensionList(w *Widget) bool {
	if w == nil {
		return false
	}
	for _, d := range w.Dimensions {
		if strings.TrimSpace(d) != "" {
			return true
		}
	}
	return false
}

func widgetDimensionCount(w *Widget) int {
	if w == nil {
		return 0
	}
	n := 0
	for _, d := range w.Dimensions {
		if strings.TrimSpace(d) != "" {
			n++
		}
	}
	return n
}

func validateWidget(w *Widget) error {
	switch w.Type {
	case WidgetText, WidgetClock, WidgetGauge, WidgetLine, WidgetProgress, WidgetHistogram:
	case "":
		return errors.New("empty widget type")
	default:
		return fmt.Errorf("unknown widget type %q", w.Type)
	}
	if w.W <= 0 || w.H <= 0 {
		return errors.New("widget w/h must be positive")
	}
	if w.Type == WidgetClock {
		return nil
	}

	composite := w.CompositeDimsExpr
	hasDims := widgetHasDimensionList(w)
	veTrim := strings.TrimSpace(w.ValueExpr)
	lines := metricexpr.NonEmptyExprLines(w.ValueExpr)

	if composite && hasDims {
		return errors.New("composite_dims_expr requires empty dimensions")
	}
	if !composite && veTrim != "" {
		return errors.New("value_expr is only allowed when composite_dims_expr is true")
	}
	if !composite && widgetDimensionCount(w) > 1 && !WidgetAllowsMultiDims(w.Type) {
		return fmt.Errorf("type %s allows only one dimension", w.Type)
	}

	if composite {
		if len(lines) == 0 {
			return errors.New("composite_dims_expr requires at least one non-empty expression line")
		}
		if !WidgetAllowsMultiExpr(w.Type) && len(lines) > 1 {
			return fmt.Errorf("type %s allows only one expression line", w.Type)
		}
		for _, line := range lines {
			_, exprOnly := metricexpr.SplitLabeledExpr(line)
			if err := metricexpr.Validate(exprOnly); err != nil {
				return fmt.Errorf("value_expr: %w", err)
			}
			ids, err := metricexpr.IdentifierNames(exprOnly)
			if err != nil {
				return fmt.Errorf("value_expr: %w", err)
			}
			if len(ids) == 0 {
				return errors.New("value_expr must reference at least one dimension name")
			}
		}
	}

	switch w.Type {
	case WidgetGauge, WidgetLine, WidgetProgress, WidgetHistogram:
		if strings.TrimSpace(w.ChartID) == "" {
			return fmt.Errorf("type %s requires chart_id", w.Type)
		}
		if composite {
			if len(lines) == 0 {
				return fmt.Errorf("type %s requires value_expr when composite_dims_expr is set", w.Type)
			}
		} else if !hasDims {
			return fmt.Errorf("type %s requires dimensions when not using composite_dims_expr", w.Type)
		}
	}
	if w.Type == WidgetText && strings.TrimSpace(w.ChartID) != "" {
		if composite {
			if len(lines) == 0 {
				return errors.New("text with chart_id requires value_expr when composite_dims_expr is set")
			}
		} else if !hasDims {
			return errors.New("text with chart_id requires dimensions when not using composite_dims_expr")
		}
	}
	if w.GaugeArcDegrees != 0 && w.GaugeArcDegrees != 180 && w.GaugeArcDegrees != 270 && w.GaugeArcDegrees != 360 {
		return errors.New("gauge_arc_degrees must be 180, 270, or 360")
	}
	return nil
}

// LoadFile loads and validates a layout JSON file.
func LoadFile(path string) (LayoutConfig, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return LayoutConfig{}, err
	}
	var c LayoutConfig
	if err := json.Unmarshal(b, &c); err != nil {
		return LayoutConfig{}, err
	}
	if err := c.Validate(); err != nil {
		return LayoutConfig{}, err
	}
	return c, nil
}

// SaveFile atomically writes a validated layout JSON file.
func SaveFile(path string, c LayoutConfig) error {
	if err := c.Validate(); err != nil {
		return err
	}
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// WidgetKey returns a stable key for a widget inside a scene.
func WidgetKey(sceneIndex, widgetIndex int, w *Widget) string {
	if w != nil && strings.TrimSpace(w.ID) != "" {
		return strings.TrimSpace(w.ID)
	}
	return fmt.Sprintf("s%d:w%d", sceneIndex, widgetIndex)
}
