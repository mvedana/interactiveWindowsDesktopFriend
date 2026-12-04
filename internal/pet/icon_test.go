//go:build windows

package pet

import (
	"bytes"
	"image/png"
	"testing"
)

func TestCharacterIconUsesTransparentSeatedSprite(t *testing.T) {
	for _, character := range testCharacters {
		t.Run(character.name, func(t *testing.T) { checkCharacterIcon(t, character.source) })
	}
}

func checkCharacterIcon(t *testing.T, source FrameSource) {
	t.Helper()
	file, err := source("frames/sit_0.png")
	if err != nil {
		t.Fatal(err)
	}
	frame, err := png.Decode(bytes.NewReader(file))
	if err != nil {
		t.Fatal(err)
	}

	var pixels [characterIconSize * characterIconSize * 4]byte
	fillIconPixels(pixels[:], frame)
	var transparent, opaque bool
	for i := 3; i < len(pixels); i += 4 {
		transparent = transparent || pixels[i] == 0
		opaque = opaque || pixels[i] == 255
	}
	if !transparent || !opaque {
		t.Fatal("expected a visible character with a transparent background")
	}

	icon := makeCharacterIcon(frame)
	if icon == 0 {
		t.Fatal("Windows could not create the character icon")
	}
	if ok, _, err := procDestroyIcon.Call(icon); ok == 0 {
		t.Fatalf("Windows could not release the character icon: %v", err)
	}
}
