// Package telemetry polls Netdata nodes, evaluates expressions, and formats widget telemetry identically for the WebUI and physical screen.
package telemetry

import (
	"fmt"
	"math"
	"strings"
)

// FormatValue formats a numeric value using either an explicit widget unit or Netdata's native chart unit.
func FormatValue(v float64, widgetUnit, chartUnits string, decimals *int) (formatted string, displayUnit string) {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return "—", ""
	}

	u := strings.ToLower(strings.TrimSpace(widgetUnit))
	if u == "" || u == "auto" {
		u = normalizeNetdataUnit(chartUnits)
	}

	switch u {
	case "percent", "%":
		d := 1
		if decimals != nil {
			d = clampDecimals(*decimals)
		}
		return fmt.Sprintf("%.*f%%", d, v), "%"

	case "bytes":
		return formatBytes(v, decimals)

	case "kib":
		return formatBytes(v*1024, decimals)

	case "mib":
		return formatBytes(v*1024*1024, decimals)

	case "gib":
		return formatBytes(v*1024*1024*1024, decimals)

	case "bps":
		return formatBitrate(v, decimals)

	case "kbps":
		// Netdata kilobits/s -> human readable MB/s or Mb/s (we display clean MiB/s / MB/s or Mbps; let's use Mbps/Gbps for bitrates, or MB/s? Wait: kilobits/s -> Mbps/Gbps or MB/s! Let's show clean Mbps / Gbps for kbps, and also support mibps/kibps for byte rates!)
		return formatBitrate(v*1000, decimals)

	case "mbps":
		return formatBitrate(v*1000*1000, decimals)

	case "kibps":
		return formatByteRate(v*1024, decimals)

	case "mibps":
		return formatByteRate(v*1024*1024, decimals)

	case "bytesps":
		return formatByteRate(v, decimals)

	case "celsius", "°c", "c":
		d := 1
		if decimals != nil {
			d = clampDecimals(*decimals)
		}
		return fmt.Sprintf("%.*f °C", d, v), "°C"

	case "watts", "w":
		d := 1
		if decimals != nil {
			d = clampDecimals(*decimals)
		}
		return fmt.Sprintf("%.*f W", d, v), "W"

	case "volts", "v":
		d := 2
		if decimals != nil {
			d = clampDecimals(*decimals)
		}
		return fmt.Sprintf("%.*f V", d, v), "V"

	case "mhz":
		if math.Abs(v) >= 1000 {
			d := 2
			if decimals != nil {
				d = clampDecimals(*decimals)
			}
			return fmt.Sprintf("%.*f GHz", d, v/1000), "GHz"
		}
		d := 0
		if decimals != nil {
			d = clampDecimals(*decimals)
		}
		return fmt.Sprintf("%.*f MHz", d, v), "MHz"

	case "rpm":
		d := 0
		if decimals != nil {
			d = clampDecimals(*decimals)
		}
		return fmt.Sprintf("%.*f RPM", d, v), "RPM"

	case "duration", "seconds":
		return formatDuration(v), ""

	case "ms", "milliseconds":
		d := 1
		if decimals != nil {
			d = clampDecimals(*decimals)
		}
		return fmt.Sprintf("%.*f ms", d, v), "ms"

	case "ops":
		if math.Abs(v) >= 1000 {
			return fmt.Sprintf("%.1fk/s", v/1000), "/s"
		}
		d := 0
		if decimals != nil {
			d = clampDecimals(*decimals)
		}
		return fmt.Sprintf("%.*f/s", d, v), "/s"

	case "none", "":
		d := smartDecimals(v)
		if decimals != nil {
			d = clampDecimals(*decimals)
		}
		return fmt.Sprintf("%.*f", d, v), ""

	default:
		// Preserve custom suffix or unrecognized Netdata unit cleanly
		d := smartDecimals(v)
		if decimals != nil {
			d = clampDecimals(*decimals)
		}
		label := strings.TrimSpace(widgetUnit)
		if label == "" || strings.EqualFold(label, "auto") {
			label = strings.TrimSpace(chartUnits)
		}
		if label == "" || strings.EqualFold(label, "load") {
			return fmt.Sprintf("%.*f", d, v), ""
		}
		return fmt.Sprintf("%.*f %s", d, v, label), label
	}
}

func normalizeNetdataUnit(chartUnits string) string {
	u := strings.ToLower(strings.TrimSpace(chartUnits))
	switch {
	case u == "" || u == "load" || u == "index" || u == "status":
		return "none"
	case strings.Contains(u, "percent") || strings.HasPrefix(u, "%"):
		return "percent"
	case u == "kib/s" || u == "kb/s" || u == "kilobytes/s":
		return "kibps"
	case u == "mib/s" || u == "mb/s" || u == "megabytes/s":
		return "mibps"
	case u == "bytes/s" || u == "b/s":
		return "bytesps"
	case u == "kilobits/s" || u == "kbit/s" || u == "kbps":
		return "kbps"
	case u == "megabits/s" || u == "mbit/s" || u == "mbps":
		return "mbps"
	case u == "bits/s" || u == "bps":
		return "bps"
	case u == "kib" || u == "kb" || u == "kilobytes":
		return "kib"
	case u == "mib" || u == "mb" || u == "megabytes":
		return "mib"
	case u == "gib" || u == "gb" || u == "gigabytes":
		return "gib"
	case u == "bytes":
		return "bytes"
	case strings.Contains(u, "celsius") || u == "c" || u == "°c":
		return "celsius"
	case u == "watts" || u == "w":
		return "watts"
	case u == "volts" || u == "v":
		return "volts"
	case u == "mhz":
		return "mhz"
	case strings.Contains(u, "rotations per minute") || u == "rpm":
		return "rpm"
	case u == "seconds":
		return "duration"
	case u == "ms" || u == "milliseconds":
		return "ms"
	case strings.Contains(u, "operations/s") || strings.Contains(u, "reads/s") || strings.Contains(u, "events/s"):
		return "ops"
	default:
		return u
	}
}

func clampDecimals(d int) int {
	if d < 0 {
		return 0
	}
	if d > 4 {
		return 4
	}
	return d
}

func smartDecimals(v float64) int {
	a := math.Abs(v)
	switch {
	case a >= 100:
		return 0
	case a >= 10:
		return 1
	default:
		return 2
	}
}

func formatBytes(b float64, decimals *int) (string, string) {
	sign := ""
	if b < 0 {
		sign = "-"
		b = -b
	}
	const (
		KiB = 1024.0
		MiB = KiB * 1024
		GiB = MiB * 1024
		TiB = GiB * 1024
	)
	var val float64
	var unit string
	switch {
	case b >= TiB:
		val, unit = b/TiB, "TiB"
	case b >= GiB:
		val, unit = b/GiB, "GiB"
	case b >= MiB:
		val, unit = b/MiB, "MiB"
	case b >= KiB:
		val, unit = b/KiB, "KiB"
	default:
		val, unit = b, "B"
	}
	d := 1
	if unit == "TiB" || unit == "GiB" {
		d = 2
	} else if unit == "B" {
		d = 0
	}
	if decimals != nil {
		d = clampDecimals(*decimals)
	}
	return fmt.Sprintf("%s%.*f %s", sign, d, val, unit), unit
}

func formatByteRate(bps float64, decimals *int) (string, string) {
	sign := ""
	if bps < 0 {
		sign = "-"
		bps = -bps
	}
	const (
		KiB = 1024.0
		MiB = KiB * 1024
		GiB = MiB * 1024
	)
	var val float64
	var unit string
	switch {
	case bps >= GiB:
		val, unit = bps/GiB, "GiB/s"
	case bps >= MiB:
		val, unit = bps/MiB, "MiB/s"
	case bps >= KiB:
		val, unit = bps/KiB, "KiB/s"
	default:
		val, unit = bps, "B/s"
	}
	d := 1
	if unit == "GiB/s" {
		d = 2
	} else if unit == "B/s" {
		d = 0
	}
	if decimals != nil {
		d = clampDecimals(*decimals)
	}
	return fmt.Sprintf("%s%.*f %s", sign, d, val, unit), unit
}

func formatBitrate(bitsPerSec float64, decimals *int) (string, string) {
	sign := ""
	if bitsPerSec < 0 {
		sign = "-"
		bitsPerSec = -bitsPerSec
	}
	// Convert to familiar MB/s & KB/s or Mbps/Gbps? For NAS users, MB/s (bytes/s) OR Mbps are both loved;
	// Netdata reports kilobits/s. Using Mbps / Gbps (1000-based) accurately preserves bitrate semantics!
	const (
		Kbps = 1000.0
		Mbps = Kbps * 1000
		Gbps = Mbps * 1000
	)
	var val float64
	var unit string
	switch {
	case bitsPerSec >= Gbps:
		val, unit = bitsPerSec/Gbps, "Gbps"
	case bitsPerSec >= Mbps:
		val, unit = bitsPerSec/Mbps, "Mbps"
	case bitsPerSec >= Kbps:
		val, unit = bitsPerSec/Kbps, "Kbps"
	default:
		val, unit = bitsPerSec, "bps"
	}
	d := 1
	if unit == "Gbps" {
		d = 2
	} else if unit == "bps" {
		d = 0
	}
	if decimals != nil {
		d = clampDecimals(*decimals)
	}
	return fmt.Sprintf("%s%.*f %s", sign, d, val, unit), unit
}

func formatDuration(sec float64) string {
	if sec < 0 {
		sec = 0
	}
	total := int64(sec)
	days := total / 86400
	hours := (total % 86400) / 3600
	mins := (total % 3600) / 60
	if days > 0 {
		return fmt.Sprintf("%dd %dh", days, hours)
	}
	if hours > 0 {
		return fmt.Sprintf("%dh %dm", hours, mins)
	}
	return fmt.Sprintf("%dm %ds", mins, total%60)
}
