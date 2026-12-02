//go:build !linux

package drm

func openPlatformSurface(opt Options) Surface {
	return newVirtualSurface("non-linux host")
}
