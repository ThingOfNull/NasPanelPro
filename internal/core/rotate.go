package core

// NormalizeRotationDegrees normalizes an angle into {0, 90, 180, 270}.
func NormalizeRotationDegrees(deg int) int {
	d := ((deg % 360) + 360) % 360
	switch d {
	case 90, 180, 270:
		return d
	default:
		return 0
	}
}
