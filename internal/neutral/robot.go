// Package neutral draws a generic character for builds without local sprites.
package neutral

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"path"
	"strconv"
	"strings"
)

var (
	outline = color.NRGBA{R: 31, G: 48, B: 62, A: 255}
	body    = color.NRGBA{R: 77, G: 181, B: 176, A: 255}
	light   = color.NRGBA{R: 148, G: 251, B: 225, A: 255}
	accent  = color.NRGBA{R: 255, G: 117, B: 144, A: 255}
)

// Frame renders one 256 by 256 transparent PNG from geometric pixel art.
func Frame(name string) ([]byte, error) {
	mode, number, found := strings.Cut(strings.TrimSuffix(path.Base(name), ".png"), "_")
	n, err := strconv.Atoi(number)
	if !found || err != nil || n < 0 || n >= 4 {
		return nil, fmt.Errorf("unknown animation frame %q", name)
	}
	pixel := image.NewNRGBA(image.Rect(0, 0, 32, 32))
	box := func(left, top, right, bottom int, tint color.NRGBA) {
		draw.Draw(pixel, image.Rect(left, top, right, bottom), image.NewUniform(tint), image.Point{}, draw.Src)
	}
	if mode == "sleep" {
		box(4, 20, 28, 30, outline)
		box(5, 21, 20, 29, body)
		box(16, 20, 28, 29, outline)
		box(17, 21, 27, 28, body)
		box(19, 23, 26, 26, outline)
		box(21, 24, 25, 25, light)
		for i := 0; i <= n; i++ {
			box(25+i, 18-2*i, 27+i, 19-2*i, light)
		}
	} else {
		lift, crouch, stride := 0, 0, 0
		switch mode {
		case "idle", "play", "stretch":
		case "walk":
			stride = [4]int{1, 3, -1, -3}[n]
		case "run":
			stride = [4]int{3, 5, -3, -5}[n]
		case "sit":
			crouch = 4
		case "jump":
			lift = [4]int{0, 3, 6, 0}[n]
		default:
			return nil, fmt.Errorf("unknown animation %q", mode)
		}
		y := crouch - lift
		box(9+stride, 24+y, 14+stride, 30-lift, outline)
		box(18-stride, 24+y, 23-stride, 30-lift, outline)
		if mode == "sit" {
			box(8, 24, 24, 30, outline)
			box(10, 25, 22, 29, body)
		}
		box(9, 15+y, 23, 26+y, outline)
		box(11, 16+y, 21, 24+y, body)
		box(14, 18+y, 18, 21+y, light)
		if mode == "stretch" {
			up := [4]int{0, 4, 7, 3}[n]
			box(6, 14+y-up, 10, 22+y, outline)
			box(22, 14+y-up, 26, 22+y, outline)
		} else {
			box(6, 18+y-stride/2, 10, 23+y-stride/2, outline)
			box(22, 18+y+stride/2, 26, 23+y+stride/2, outline)
		}
		box(7, 6+y, 25, 16+y, outline)
		box(9, 7+y, 23, 15+y, body)
		box(10, 9+y, 22, 13+y, outline)
		eyeHeight := 2
		if n == 2 && (mode == "idle" || mode == "sit") {
			eyeHeight = 1
		}
		box(12, 10+y, 14, 10+y+eyeHeight, light)
		box(18, 10+y, 20, 10+y+eyeHeight, light)
		box(15, 4+y, 17, 7+y, outline)
		box(14, 3+y, 18, 5+y, accent)
		if mode == "play" {
			box(12, 18+y, 15, 21+y, accent)
			box(17, 18+y, 20, 21+y, accent)
			box(12, 20+y, 20, 22+y, accent)
			box(14, 22+y, 18, 23+y, accent)
			box(15, 23+y, 17, 24+y, accent)
		}
	}
	result := image.NewNRGBA(image.Rect(0, 0, 256, 256))
	for y := range 256 {
		for x := range 256 {
			result.SetNRGBA(x, y, pixel.NRGBAAt(x/8, y/8))
		}
	}
	var data bytes.Buffer
	if err := png.Encode(&data, result); err != nil {
		return nil, err
	}
	return data.Bytes(), nil
}
