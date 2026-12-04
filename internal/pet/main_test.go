//go:build windows

package pet

import (
	"bytes"
	"fmt"
	"image"
	_ "image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/mvedana/interactiveWindowsDesktopFriend/internal/neutral"
)

const (
	testSmallSize  = 96
	testMediumSize = 144
	testLargeSize  = 208
)

func testAssetReader(command string) FrameSource {
	return func(name string) ([]byte, error) { return os.ReadFile(filepath.Join("..", "..", "cmd", command, name)) }
}

var testCharacters = []struct {
	name   string
	source FrameSource
	side   int
}{
	{"cat", testAssetReader("desktopcat"), 224},
	{"neutral companion", neutral.Frame, 256},
}

func TestPublicFrames(t *testing.T) {
	modes := []string{"idle", "walk", "run", "sit", "sleep", "jump", "stretch", "play"}
	for _, character := range testCharacters {
		t.Run(character.name, func(t *testing.T) {
			for _, mode := range modes {
				for frame := 0; frame < 4; frame++ {
					name := fmt.Sprintf("frames/%s_%d.png", mode, frame)
					data, err := character.source(name)
					if err != nil {
						t.Fatalf("open %s: %v", name, err)
					}
					conf, _, err := image.DecodeConfig(bytes.NewReader(data))
					if err != nil {
						t.Fatalf("decode %s: %v", name, err)
					}
					if conf.Width != character.side || conf.Height != character.side {
						t.Fatalf("invalid dimensions for %s: %dx%d", name, conf.Width, conf.Height)
					}
				}
			}
		})
	}
}
