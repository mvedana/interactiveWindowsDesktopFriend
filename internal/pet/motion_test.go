//go:build windows

package pet

import (
	"math"
	"testing"
)

func TestRestHoldsPoseAndPosition(t *testing.T) {
	m := motion{area: rect{Right: 1920, Bottom: 1040}, side: testMediumSize, x: 900, y: 1040}
	random := func() float64 { t.Fatal("rest ended early"); return 0 }
	m.change("idle", 5)
	for i := 0; i < 125; i++ {
		m.step(.016, point{}, false, nil, random)
		if m.x != 900 || m.y != 1040 || m.animation() != 0 {
			t.Fatalf("idle changed before 2 seconds: %+v", m)
		}
	}
	m.change("sleep", 40)
	m.elapsed = 2.6
	pose := m.animation()
	for i := 0; i < 40; i++ {
		m.step(.016, point{}, false, nil, random)
		if m.x != 900 || m.y != 1040 || m.animation() != pose {
			t.Fatalf("sleep shifted or cycled rapidly: %+v", m)
		}
	}
}

func TestOriginalActivityDurations(t *testing.T) {
	m := motion{area: rect{Right: 1920, Bottom: 1040}, side: testMediumSize, x: 900, y: 1040}
	for _, tc := range []struct {
		roll     float64
		mode     string
		duration float64
	}{
		{.20, "walk", 8},
		{.40, "run", 2.65},
		{.50, "idle", 5.5},
		{.60, "sit", 5},
		{.75, "play", 1.9},
		{.80, "stretch", 3},
		{.90, "jump", .8},
		{.95, "sleep", 30.5},
	} {
		first := true
		m.choose(func() float64 {
			if first {
				first = false
				return tc.roll
			}
			return .5
		})
		if m.mode != tc.mode || m.until != tc.duration || m.elapsed != 0 {
			t.Fatalf("choice %.2f = %s %.2fs, want %s %.2fs", tc.roll, m.mode, m.until, tc.mode, tc.duration)
		}
	}
}

func TestReachingDestinationStartsPause(t *testing.T) {
	m := motion{area: rect{Right: 1920, Bottom: 1040}, side: testMediumSize, x: 900, y: 1040, targetX: 901, targetY: 1040}
	m.change("walk", 10)
	m.step(.016, point{}, false, nil, func() float64 { return .5 })
	if m.mode != "idle" || m.until < .8 || m.until > 2.5 {
		t.Fatalf("destination did not lead to an idle pause: %+v", m)
	}
}

func TestTaskbarLockWhileFollowingCursor(t *testing.T) {
	first := rect{Right: 1920, Bottom: 1040}
	second := rect{Left: 1920, Top: -120, Right: 3840, Bottom: 920}
	cursor := point{X: 2900, Y: 40}
	areaAt := func(point) rect { return second }
	random := func() float64 { return .5 }

	for _, tc := range []struct {
		name  string
		extra bool
	}{
		{"locked", false},
		{"free", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := motion{
				area: first, side: testMediumSize, x: 900, y: 1040,
				followMouse: true, extra: tc.extra,
			}
			m.change("idle", 3)
			for range 50 {
				m.step(.016, cursor, true, areaAt, random)
				if !tc.extra && (m.y != 920 || m.targetY != 920 || m.vy != 0) {
					t.Fatalf("left the taskbar on the cursor's monitor: %+v", m)
				}
			}
			if m.x <= 1920 {
				t.Fatal("the character did not follow horizontally onto the second monitor")
			}
			if tc.extra && (m.y >= 920 || m.targetY >= 920) {
				t.Fatalf("allowed vertical tracking did not move above the taskbar: %+v", m)
			}
		})
	}
}

func TestPassingPointerLeavesAutonomousActivityAlone(t *testing.T) {
	random := func() float64 { return .5 }
	for _, mode := range []string{"idle", "walk", "sit", "sleep", "stretch", "play"} {
		t.Run(mode, func(t *testing.T) {
			original := motion{area: rect{Right: 1920, Bottom: 1040}, side: testMediumSize,
				x: 700, y: 1040, targetX: 1200, targetY: 1040}
			original.change(mode, 5)
			withPointer, withoutPointer := original, original
			for i := range 25 {
				cursor := point{X: int32(600 + i*8), Y: 970}
				withPointer.step(.016, cursor, true, func(point) rect {
					t.Fatal("passing pointer retargeted autonomous movement")
					return rect{}
				}, random)
				withoutPointer.step(.016, point{}, false, nil, random)
			}
			if withPointer != withoutPointer {
				t.Fatalf("the cursor changed active motion: %+v, want %+v", withPointer, withoutPointer)
			}
		})
	}
}

func TestContinuousFollowDoesNotBackAwayFromNearPointer(t *testing.T) {
	area := rect{Right: 1920, Bottom: 1040}
	for _, direction := range []int32{-1, 1} {
		m := motion{area: area, side: testMediumSize, x: 700, y: 1040, followMouse: true}
		m.change("idle", 3)
		cursor := point{X: 700 + direction*int32(.6*float64(m.side)), Y: 950}
		m.step(.016, cursor, true, func(point) rect { return area }, func() float64 { return .5 })
		if m.x != 700 || m.targetX != 700 || m.mode != "idle" {
			t.Fatalf("close pointer caused retreat: %+v", m)
		}
	}
}

func TestDisablingVerticalMovementSnapsToTaskbarEvenWhenPaused(t *testing.T) {
	p := petApp{
		motion: motion{
			area: rect{Right: 1920, Bottom: 1040}, side: testMediumSize,
			x: 900, y: 800, targetY: 430, vy: -80, extra: true,
		},
		paused: true,
	}
	p.command(menuExtra)
	if p.extra || p.y != 1040 || p.targetY != 1040 || p.vy != 0 {
		t.Fatalf("disabling vertical movement left a stale height or velocity: %+v", p.motion)
	}
}

func TestTravelFramesTouchTaskbarWhenLocked(t *testing.T) {
	frames, err := loadFrames(testAssetReader("desktopcat"))
	if err != nil {
		t.Fatal(err)
	}
	for _, side := range []int{testSmallSize, testMediumSize, testLargeSize} {
		p := petApp{
			motion: motion{area: rect{Right: 1920, Bottom: 1040}, side: side, x: 900, y: 1040},
			frames: frames,
		}
		for mode, interval := range map[string]float64{"walk": .145, "run": .092} {
			p.mode = mode
			for i := range 4 {
				p.elapsed = (float64(i) + .5) * interval
				pose := p.currentPose()
				frame := frames[mode][i].image
				bounds := frame.Bounds()
				bottom := 0
				for y := range side {
					for x := range side {
						_, _, _, alpha := frame.At(bounds.Min.X+x*bounds.Dx()/side, bounds.Min.Y+y*bounds.Dy()/side).RGBA()
						if alpha >= 0x4000 {
							bottom = y + 1
						}
					}
				}
				if pose.frame != i || bottom == 0 || math.Abs(float64(pose.y+bottom)-p.y) > 2 {
					t.Fatalf("%s frame %d at size %d ends at %d near floor %v", mode, i, side, pose.y+bottom, p.y)
				}
			}
		}
	}
}
