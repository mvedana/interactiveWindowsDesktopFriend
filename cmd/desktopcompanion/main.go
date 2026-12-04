//go:build windows

package main

import "github.com/mvedana/interactiveWindowsDesktopFriend/internal/pet"

func main() {
	pet.Run(pet.Config{
		Title: "Desktop Companion", WindowClass: "HumanDesktopCompanionWindowFixed",
		MutexName: `Local\HumanDesktopCompanion-2026`,
		SmallSize: 96, MediumSize: 160, LargeSize: 208,
		Human: true, FeetOffset: 240.0 / 256.0,
	}, readFrame)
}
