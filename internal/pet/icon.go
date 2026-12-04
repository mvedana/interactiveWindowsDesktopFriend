//go:build windows

package pet

import (
	"image"
	"unsafe"
)

const characterIconSize = 32

type iconInfo struct {
	isIcon   int32
	xHotspot uint32
	yHotspot uint32
	mask     uintptr
	color    uintptr
}

// Both original programs used the first seated pose as their notification icon.
func makeCharacterIcon(frame image.Image) uintptr {
	if frame == nil || frame.Bounds().Empty() {
		return 0
	}
	const side = characterIconSize
	color, bits := createDIB(side)
	if color == 0 {
		return 0
	}
	defer procDeleteObject.Call(color)

	fillIconPixels(unsafe.Slice((*byte)(bits), side*side*4), frame)

	// A zero AND mask lets the color bitmap's alpha channel define transparency.
	var maskPixels [side * side / 8]byte
	mask, _, _ := procCreateBitmap.Call(side, side, 1, 1, uintptr(unsafe.Pointer(&maskPixels[0])))
	if mask == 0 {
		return 0
	}
	defer procDeleteObject.Call(mask)

	// CreateIconIndirect copies the unselected bitmaps.
	info := iconInfo{isIcon: 1, mask: mask, color: color}
	icon, _, _ := procCreateIconIndirect.Call(uintptr(unsafe.Pointer(&info)))
	return icon
}

func fillIconPixels(pixels []byte, frame image.Image) {
	const side = characterIconSize
	bounds := frame.Bounds()
	for y := range side {
		top := bounds.Min.Y + y*bounds.Dy()/side
		bottom := max(top+1, bounds.Min.Y+(y+1)*bounds.Dy()/side)
		for x := range side {
			left := bounds.Min.X + x*bounds.Dx()/side
			right := max(left+1, bounds.Min.X+(x+1)*bounds.Dx()/side)
			var red, green, blue, alpha uint32
			for sy := top; sy < bottom; sy++ {
				for sx := left; sx < right; sx++ {
					r, g, b, a := frame.At(sx, sy).RGBA()
					red, green, blue, alpha = red+r, green+g, blue+b, alpha+a
				}
			}
			scale := uint32((right-left)*(bottom-top)) * 257
			i := (y*side + x) * 4
			pixels[i] = byte((blue + scale/2) / scale)
			pixels[i+1] = byte((green + scale/2) / scale)
			pixels[i+2] = byte((red + scale/2) / scale)
			pixels[i+3] = byte((alpha + scale/2) / scale)
		}
	}
}
