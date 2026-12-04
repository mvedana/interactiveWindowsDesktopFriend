//go:build windows && companion_sprites

package main

import (
	"embed"
	"strings"
)

//go:embed local-sprites/idle_[0-3].png local-sprites/walk_[0-3].png local-sprites/run_[0-3].png local-sprites/sit_[0-3].png
//go:embed local-sprites/sleep_[0-3].png local-sprites/jump_[0-3].png local-sprites/stretch_[0-3].png local-sprites/play_[0-3].png
var localSprites embed.FS

func readFrame(name string) ([]byte, error) {
	return localSprites.ReadFile("local-sprites/" + strings.TrimPrefix(name, "frames/"))
}
