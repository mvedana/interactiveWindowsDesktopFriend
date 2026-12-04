//go:build windows

package main

import (
	"embed"

	"github.com/mvedana/interactiveWindowsDesktopFriend/internal/pet"
)

//go:embed frames/*.png
var frames embed.FS

func main() {
	pet.Run(pet.Config{
		Title: "Desktop Cat v2", WindowClass: "WhiteCatDesktopPetWindowFixed",
		MutexName: `Local\WhiteCatDesktopPet-2026`,
		SmallSize: 96, MediumSize: 144, LargeSize: 208,
		RoamByDefault: true, FeetOffset: 208.0 / 224.0,
	}, frames.ReadFile)
}
