//go:build windows && !companion_sprites

package main

import "github.com/mvedana/interactiveWindowsDesktopFriend/internal/neutral"

func readFrame(name string) ([]byte, error) {
	return neutral.Frame(name)
}
