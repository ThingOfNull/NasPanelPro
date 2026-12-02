package cfg

import (
	"os"
	"strconv"
	"strings"
)

// Config holds runtime configuration overridable via environment variables.
type Config struct {
	HTTPListenAddr string
	LayoutPath     string
	NodesPath      string

	DRMDevice      string
	DRMConnector   string
	DRMDisable     bool
	RotateDeg      int
	RotateOverride bool
	ChromiumBin    string
	CDPPort        int
	RefreshMS      int
}

// DefaultConfig returns sensible defaults for Docker and bare-metal runs.
func DefaultConfig() Config {
	return Config{
		HTTPListenAddr: ":8090",
		LayoutPath:     "configs/layout.json",
		NodesPath:      "configs/nodes.json",
		DRMDevice:      "",
		DRMConnector:   "",
		DRMDisable:     false,
		RotateDeg:      0,
		RotateOverride: false,
		ChromiumBin:    "",
		CDPPort:        9222,
		RefreshMS:      1000,
	}
}

// ApplyEnv overrides Config fields from environment variables.
func ApplyEnv(c *Config) {
	if v := strings.TrimSpace(os.Getenv("NASPANEL_HTTP_ADDR")); v != "" {
		c.HTTPListenAddr = v
	}
	if v := strings.TrimSpace(os.Getenv("NASPANEL_LAYOUT_PATH")); v != "" {
		c.LayoutPath = v
	}
	if v := strings.TrimSpace(os.Getenv("NASPANEL_NODES_PATH")); v != "" {
		c.NodesPath = v
	}
	if v := strings.TrimSpace(os.Getenv("NASPANEL_DRM_DEVICE")); v != "" {
		c.DRMDevice = v
	}
	if v := strings.TrimSpace(os.Getenv("NASPANEL_DRM_CONNECTOR")); v != "" {
		c.DRMConnector = v
	}
	if os.Getenv("NASPANEL_DRM_DISABLE") == "1" || strings.EqualFold(os.Getenv("NASPANEL_DRM_DISABLE"), "true") {
		c.DRMDisable = true
	}
	if v := strings.TrimSpace(os.Getenv("NASPANEL_ROTATE")); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			c.RotateDeg = n
			c.RotateOverride = true
		}
	}
	if v := strings.TrimSpace(os.Getenv("NASPANEL_CHROMIUM_BIN")); v != "" {
		c.ChromiumBin = v
	}
	if v := strings.TrimSpace(os.Getenv("NASPANEL_CDP_PORT")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n < 65536 {
			c.CDPPort = n
		}
	}
	if v := strings.TrimSpace(os.Getenv("NASPANEL_REFRESH_MS")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 200 && n <= 30000 {
			c.RefreshMS = n
		}
	}
}
