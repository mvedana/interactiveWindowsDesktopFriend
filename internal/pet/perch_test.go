//go:build windows

package pet

import (
	"runtime"
	"testing"
	"time"
	"unsafe"
)

func TestPerchFallsOntoNextVisibleEdgeAndThenTaskbar(t *testing.T) {
	area := rect{Right: 1920, Bottom: 1040}
	upper := windowSurface{hwnd: 1, bounds: rect{Left: 400, Right: 1200, Top: 300, Bottom: 380}}
	lower := windowSurface{hwnd: 2, bounds: rect{Left: 500, Right: 1000, Top: 580, Bottom: 820}}
	p := petApp{motion: motion{area: area, side: testMediumSize, x: 700, y: 309, followMouse: true}}

	p.placeCharacter(point{X: 700, Y: 200}, []windowSurface{upper, lower})
	if p.perch.support != upper || p.mode != "sit" || p.y != 300 {
		t.Fatalf("character did not attach to the top edge: %+v", p.perch)
	}
	p.stepOnPerch(.016, point{X: 700, Y: 40}, true, func() float64 { return .5 })
	if p.x != 700 || p.y != 300 || p.perch.support != upper {
		t.Fatal("vertical pointer movement disturbed a perched character")
	}

	moved := windowSurface{hwnd: upper.hwnd, bounds: rect{Left: 410, Right: 1200, Top: 390, Bottom: 780}}
	p.checkPerch(moved.bounds, true)
	if !p.perch.falling || p.y != 300 || p.perch.from != upper.hwnd {
		t.Fatal("moving the support did not start a vertical fall from the old edge")
	}
	for range 200 {
		if !p.perch.falling {
			break
		}
		p.advanceFall(.016, []windowSurface{moved, lower})
	}
	if p.perch.support != lower || p.y != 580 || p.x != 700 {
		t.Fatalf("did not land on the lower window: %+v, y=%v", p.perch, p.y)
	}

	p.checkPerch(rect{}, false)
	for range 200 {
		if !p.perch.falling {
			break
		}
		p.advanceFall(.016, nil)
	}
	if p.perch.active() || p.y != p.floor() || p.mode != "idle" {
		t.Fatalf("did not land at the taskbar: %+v, y=%v", p.perch, p.y)
	}
}

func TestPerchedCharacterWalksAndRestsWithinWindowEdges(t *testing.T) {
	window := windowSurface{hwnd: 1, bounds: rect{Left: 400, Right: 1000, Top: 320, Bottom: 800}}
	p := petApp{motion: motion{area: rect{Right: 1920, Bottom: 1040}, side: testMediumSize, x: 700}}
	p.sitOn(window)
	random := func() float64 { return 1 }
	firstX := p.x
	sawMove, sawRest := false, false
	for range 600 {
		p.stepOnPerch(.016, point{}, false, random)
		pose := p.currentPose()
		if p.perch.support != window || p.y != 320 || pose.x < 400 || pose.x+pose.side > 1000 {
			t.Fatalf("left the supporting edge: x=%v y=%v pose=%+v", p.x, p.y, pose)
		}
		sawMove = sawMove || p.x != firstX && p.mode == "walk"
		sawRest = sawRest || sawMove && p.mode == "sit"
	}
	if !sawMove || !sawRest {
		t.Fatal("the character did not alternate walking and resting on the window")
	}
}

func TestPerchedPointerTrackingStopsAtEachEdge(t *testing.T) {
	window := windowSurface{hwnd: 1, bounds: rect{Left: 400, Right: 900, Top: 480, Bottom: 800}}
	p := petApp{motion: motion{area: rect{Right: 1920, Bottom: 1040}, side: testMediumSize, x: 600, followMouse: true}}
	p.sitOn(window)
	for _, cursor := range []point{{X: 1500, Y: 20}, {X: 100, Y: 900}} {
		for range 450 {
			p.stepOnPerch(.016, cursor, true, func() float64 { return .5 })
		}
		left, right, _ := p.perchLimits()
		want := right
		if cursor.X < window.bounds.Left {
			want = left
		}
		if p.x != want || p.y != 480 || p.mode != "sit" || p.perch.support != window {
			t.Fatalf("mouse tracking escaped the edge or did not stop: x=%v y=%v mode=%s", p.x, p.y, p.mode)
		}
	}
}

func TestCursorOverPerchedCharacterKeepsCurrentActivity(t *testing.T) {
	window := windowSurface{hwnd: 1, bounds: rect{Left: 400, Right: 900, Top: 480, Bottom: 800}}
	p := petApp{motion: motion{area: rect{Right: 1920, Bottom: 1040}, side: testMediumSize, x: 600, followMouse: true}}
	p.sitOn(window)
	p.lastPose = renderedPose{x: 600 - testMediumSize/2, y: 480 - testMediumSize, side: testMediumSize, mode: "sit"}
	p.poseValid = true
	cursor := point{X: 640, Y: 420}
	if !p.pointerOverCharacter(cursor) {
		t.Fatal("cursor over the rendered character was not detected")
	}
	random := func() float64 { return .5 }
	for range 250 {
		p.stepOnPerch(.016, cursor, !p.pointerOverCharacter(cursor), random)
	}
	if p.x != 600 || p.mode != "sit" || p.elapsed <= 2 {
		t.Fatalf("hover interrupted sitting on the window: %+v", p.motion)
	}
	p.change("walk", 0)
	p.targetX = 500
	p.stepOnPerch(.016, cursor, !p.pointerOverCharacter(cursor), random)
	if p.x >= 600 || p.mode != "walk" || p.targetX != 500 {
		t.Fatalf("hover changed the direction of an existing walk: %+v", p.motion)
	}
}

func TestPerchedCharacterFitsNarrowWindowAndRespectsPause(t *testing.T) {
	window := windowSurface{hwnd: 1, bounds: rect{Left: 400, Right: 900, Top: 320, Bottom: 800}}
	p := petApp{motion: motion{area: rect{Right: 1920, Bottom: 1040}, side: testLargeSize, x: 760}, paused: true}
	p.sitOn(window)
	p.perch.pollAt = time.Now().Add(time.Minute)
	p.lastTick = time.Now().Add(-time.Second)
	p.tick(time.Now())
	if p.x != 760 || p.elapsed != 0 {
		t.Fatal("pause did not stop movement along the edge")
	}

	narrow := window.bounds
	narrow.Right = 480
	p.checkPerch(narrow, true)
	pose := p.currentPose()
	if p.perch.falling || p.y != 320 || pose.x != 400 || pose.side != 80 || p.side != testLargeSize {
		t.Fatalf("the character did not fit the resized window: pose=%+v perch=%+v", pose, p.perch)
	}
	p.checkPerch(rect{}, false)
	if !p.perch.falling || p.currentPose().side != testLargeSize {
		t.Fatal("falling did not restore the selected size")
	}
}

func TestPerchSkipsCoveredEdgeAndAcceptsPointerAtEdge(t *testing.T) {
	area := rect{Right: 1920, Bottom: 1040}
	cover := windowSurface{hwnd: 9, bounds: rect{Left: 400, Right: 1000, Top: 200, Bottom: 460}}
	covered := windowSurface{hwnd: 1, bounds: rect{Left: 400, Right: 1000, Top: 275, Bottom: 700}}
	open := windowSurface{hwnd: 2, bounds: rect{Left: 520, Right: 900, Top: 760, Bottom: 900}}
	surfaces := []windowSurface{cover, covered, open}
	if got := surfaceBetween(surfaces, 700, 260, 900, 260, 0, area); got != open {
		t.Fatalf("selected an edge hidden behind another window: %+v", got)
	}
	p := petApp{motion: motion{area: area, x: 700, y: 820, side: testMediumSize}}
	p.placeCharacter(point{X: 720, Y: 764}, surfaces)
	if p.perch.support != open || p.y != 760 {
		t.Fatal("pointer close to the window top did not snap to the edge")
	}
}

func TestDragKeepsGrabOffsetAndReleasesOldPerch(t *testing.T) {
	start := point{X: 450, Y: 250}
	p := petApp{motion: motion{area: workAreaAt(start), side: testMediumSize, x: 470, y: 310}}
	old := windowSurface{hwnd: 1, bounds: rect{Left: 220, Right: 760, Top: 310, Bottom: 570}}
	p.sitOn(old)
	p.pressCharacter(start)
	p.dragCharacter(point{X: 452, Y: 252})
	if p.drag.active || p.perch.support != old {
		t.Fatal("a small pointer movement detached a seated character")
	}

	cursor := point{X: 650, Y: 400}
	p.dragCharacter(cursor)
	if !p.drag.active || p.perch.active() ||
		p.x != bounded(670, p.left(), p.right()) ||
		p.y != bounded(460, float64(p.area.Top)+20, p.floor()) {
		t.Fatalf("drag did not maintain the original grab offset: x=%v y=%v", p.x, p.y)
	}
}

func TestPerchDetectsMovementOfNativeWindow(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hwnd, _, err := procCreateWindowExW.Call(0, uintptr(unsafe.Pointer(utf16("STATIC"))),
		uintptr(unsafe.Pointer(utf16("Verifica appoggio sul bordo"))), wsPopup,
		200, 320, 260, 140, 0, 0, 0, 0)
	if hwnd == 0 {
		t.Fatalf("create test window: %v", err)
	}
	defer procDestroyWindow.Call(hwnd)
	procShowWindow.Call(hwnd, 4) // SW_SHOWNOACTIVATE
	first, ok := desktopWindowBounds(hwnd)
	if !ok {
		t.Fatal("Windows did not report the test window as an eligible surface")
	}
	found := false
	for _, surface := range visibleWindowSurfaces() {
		found = found || surface.hwnd == hwnd
	}
	if !found {
		t.Fatal("desktop enumeration missed the test window")
	}
	p := petApp{motion: motion{side: testMediumSize, x: float64(first.Left + 60)}}
	p.sitOn(windowSurface{hwnd: hwnd, bounds: first})
	moved, _, err := procSetWindowPos.Call(hwnd, 0, 242, 372, 0, 0, swpMoveOnly)
	if moved == 0 {
		t.Fatalf("move test window: %v", err)
	}
	second, ok := desktopWindowBounds(hwnd)
	p.checkPerch(second, ok)
	if !ok || second == first || !p.perch.falling || p.y != float64(first.Top) {
		t.Fatalf("moving the native window did not detach the character: before=%+v after=%+v", first, second)
	}
	procShowWindow.Call(hwnd, 7) // SW_SHOWMINNOACTIVE
	if _, ok := desktopWindowBounds(hwnd); ok {
		t.Fatal("a minimized window was still an eligible landing surface")
	}
	procShowWindow.Call(hwnd, swHide)
	if _, ok := desktopWindowBounds(hwnd); ok {
		t.Fatal("a hidden window was still an eligible landing surface")
	}
}
