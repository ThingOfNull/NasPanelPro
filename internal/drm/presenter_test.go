package drm

import (
	"image"
	"image/color"
	"testing"
)

func TestBlitRotate90AndPitch(t *testing.T) {
	// Logical 4x2 -> Physical 2x4 (with padded pitch = 16 instead of 8!)
	src := image.NewRGBA(image.Rect(0, 0, 4, 2))
	// Top-left (0,0) = Red (255, 0, 0)
	src.SetRGBA(0, 0, color.RGBA{R: 255, G: 0, B: 0, A: 255})
	// Top-right (3,0) = Green (0, 255, 0)
	src.SetRGBA(3, 0, color.RGBA{R: 0, G: 255, B: 0, A: 255})
	// Bottom-left (0,1) = Blue (0, 0, 255)
	src.SetRGBA(0, 1, color.RGBA{R: 0, G: 0, B: 255, A: 255})

	dstW, dstH, pitch := 2, 4, 16
	dst := make([]byte, dstH*pitch)
	BlitRGBAtoXRGB8888(src, dst, dstW, dstH, pitch, 90, 100)

	// Under 90 deg CW: (sx, sy) -> (dstW-1-sy, sx)
	// (0,0) -> (1, 0) Red => XRGB little-endian: B=0, G=0, R=255
	offRed := 0*pitch + 1*4
	if dst[offRed+2] != 255 || dst[offRed+1] != 0 || dst[offRed+0] != 0 {
		t.Fatalf("red pixel mismatch at (1,0): %v", dst[offRed:offRed+4])
	}
	// (3,0) -> (1, 3) Green
	offGreen := 3*pitch + 1*4
	if dst[offGreen+1] != 255 {
		t.Fatalf("green pixel mismatch at (1,3): %v", dst[offGreen:offGreen+4])
	}
	// (0,1) -> (0, 0) Blue
	offBlue := 0*pitch + 0*4
	if dst[offBlue+0] != 255 {
		t.Fatalf("blue pixel mismatch at (0,0): %v", dst[offBlue:offBlue+4])
	}
}

func TestBlitBrightness(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 1, 1))
	src.SetRGBA(0, 0, color.RGBA{R: 200, G: 100, B: 50, A: 255})
	dst := make([]byte, 4)
	BlitRGBAtoXRGB8888(src, dst, 1, 1, 4, 0, 50)
	if dst[2] < 95 || dst[2] > 105 || dst[1] < 45 || dst[1] > 55 {
		t.Fatalf("brightness 50%% mismatch: %v", dst)
	}
}
