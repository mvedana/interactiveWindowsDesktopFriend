//go:build windows

package pet

import (
	"math"
	"math/rand"
	"time"
)

type windowSurface struct {
	hwnd   uintptr
	bounds rect
}

func (s windowSurface) spans(x float64) bool {
	return x >= float64(s.bounds.Left) && x < float64(s.bounds.Right)
}

// Surfaces are supplied in front-to-back order. A covered top edge is not a landing point.
func surfaceBetween(surfaces []windowSurface, x, firstY, lastY, nearestTo float64, exclude uintptr, area rect) windowSurface {
	best := windowSurface{}
	distance := math.Inf(1)
	for i, surface := range surfaces {
		y := float64(surface.bounds.Top)
		if surface.hwnd == exclude || !surface.spans(x) || y < firstY || y > lastY ||
			y < float64(area.Top)+20 || y >= float64(area.Bottom) {
			continue
		}
		covered := false
		for _, other := range surfaces[:i] {
			if other.hwnd != exclude && other.spans(x) && y >= float64(other.bounds.Top) && y < float64(other.bounds.Bottom) {
				covered = true
				break
			}
		}
		if d := math.Abs(y - nearestTo); !covered && d < distance {
			best, distance = surface, d
		}
	}
	return best
}

type windowPerch struct {
	support  windowSurface
	pollAt   time.Time
	falling  bool
	from     uintptr
	speed    float64
	reacting bool
}

func (w windowPerch) active() bool { return w.support.hwnd != 0 || w.falling }

type petDrag struct {
	pressed bool
	active  bool
	start   point
	offsetX float64
	offsetY float64
}

func (p *petApp) pressCharacter(cursor point) {
	p.drag = petDrag{
		pressed: true, start: cursor,
		offsetX: p.x - float64(cursor.X), offsetY: p.y - float64(cursor.Y),
	}
}

func (p *petApp) dragCharacter(cursor point) {
	if !p.drag.pressed {
		return
	}
	if !p.drag.active {
		dx := float64(cursor.X) - float64(p.drag.start.X)
		dy := float64(cursor.Y) - float64(p.drag.start.Y)
		if dx*dx+dy*dy < 36 {
			return
		}
		p.drag.active = true
		p.perch = windowPerch{}
		p.stopMotion()
		p.change("sit", 3)
	}
	p.area = workAreaAt(cursor)
	p.x = bounded(float64(cursor.X)+p.drag.offsetX, p.left(), p.right())
	p.y = bounded(float64(cursor.Y)+p.drag.offsetY, float64(p.area.Top)+20, p.floor())
	p.render()
}

func (p *petApp) releaseCharacter(cursor point) {
	p.dragCharacter(cursor)
	dragged := p.drag.active
	p.drag = petDrag{}
	if !dragged {
		p.react()
		return
	}
	p.placeCharacter(cursor, visibleWindowSurfaces())
	p.render()
}

func (p *petApp) placeCharacter(cursor point, surfaces []windowSurface) {
	tolerance := max(16, float64(p.side)*.17)
	support := surfaceBetween(surfaces, p.x, p.y-tolerance, p.y+tolerance, p.y, 0, p.area)
	if support.hwnd == 0 {
		y := float64(cursor.Y)
		support = surfaceBetween(surfaces, p.x, y-12, y+12, y, 0, p.area)
	}
	switch {
	case support.hwnd != 0:
		p.sitOn(support)
	case p.y >= p.floor()-1:
		p.landOnTaskbar()
	default:
		p.beginFall(0)
	}
}

func (p *petApp) stopMotion() {
	p.targetX, p.targetY = p.x, p.y
	p.vx, p.vy = 0, 0
	p.sleepOnArrival = false
}

func (p *petApp) sitOn(surface windowSurface) {
	p.perch = windowPerch{support: surface}
	p.y = float64(surface.bounds.Top)
	left, right, _ := p.perchLimits()
	p.x = bounded(p.x, left, right)
	p.stopMotion()
	p.change("sit", 2)
}

// Keep the full sprite on the part of the window visible on the current monitor.
func (p *petApp) perchLimits() (left, right float64, side int) {
	bounds := p.perch.support.bounds
	start, end := bounds.Left, bounds.Right
	if visibleStart, visibleEnd := max(start, p.area.Left), min(end, p.area.Right); visibleStart < visibleEnd {
		start, end = visibleStart, visibleEnd
	}
	side = max(1, min(p.side, int(end-start)))
	half := float64(side) / 2
	return float64(start) + half, float64(end) - half, side
}

func (p *petApp) fitOnPerch() {
	left, right, _ := p.perchLimits()
	p.x = bounded(p.x, left, right)
	p.targetX = bounded(p.targetX, left, right)
}

func (p *petApp) beginFall(from uintptr) {
	p.perch = windowPerch{falling: true, from: from}
	p.stopMotion()
	p.change("jump", 1)
	p.elapsed = .4
}

func (p *petApp) landOnTaskbar() {
	p.perch = windowPerch{}
	p.pinToFloor()
	p.stopMotion()
	p.change("idle", 3)
}

func (p *petApp) checkPerch(bounds rect, present bool) {
	old := p.perch.support
	if !present || old.bounds.Left != bounds.Left || old.bounds.Top != bounds.Top {
		p.beginFall(old.hwnd)
		return
	}
	if bounds != old.bounds {
		p.perch.support.bounds = bounds
		p.fitOnPerch()
	}
}

func (p *petApp) advanceFall(dt float64, surfaces []windowSurface) {
	p.perch.speed = min(1700, p.perch.speed+1850*dt)
	nextY := min(p.floor(), p.y+p.perch.speed*dt)
	surface := surfaceBetween(surfaces, p.x, p.y+.001, nextY, p.y, p.perch.from, p.area)
	switch {
	case surface.hwnd != 0:
		p.sitOn(surface)
	case nextY >= p.floor():
		p.landOnTaskbar()
	default:
		p.y = nextY
	}
}

func (p *petApp) tickPerch(now time.Time, dt float64) {
	if p.perch.support.hwnd != 0 {
		if !now.Before(p.perch.pollAt) {
			p.perch.pollAt = now.Add(50 * time.Millisecond)
			bounds, ok := desktopWindowBounds(p.perch.support.hwnd)
			p.checkPerch(bounds, ok)
		}
		if !p.perch.falling && !p.paused {
			cursor, cursorOK := p.trackingCursor()
			p.stepOnPerch(dt, cursor, cursorOK, rand.Float64)
		}
	}
	if p.perch.falling {
		p.advanceFall(dt, visibleWindowSurfaces())
	}
}

func (p *petApp) stepOnPerch(dt float64, cursor point, cursorOK bool, random func() float64) {
	p.elapsed += dt
	if p.perch.reacting {
		if p.elapsed >= p.until {
			p.perch.reacting = false
			p.change("sit", 2)
		}
		return
	}

	left, right, side := p.perchLimits()
	if right-left < 8 {
		if p.mode != "sit" {
			p.change("sit", 2)
		}
		return
	}

	if p.followMouse {
		if cursorOK {
			p.targetX = bounded(float64(cursor.X), left, right)
		}
		if p.mode != "walk" && (!cursorOK || math.Abs(p.targetX-p.x) <= 5) {
			return
		}
	} else if p.mode != "walk" {
		if p.elapsed < p.until {
			return
		}
		p.targetX = left + random()*(right-left)
		if math.Abs(p.targetX-p.x) < min(float64(side)*.35, (right-left)/2) {
			p.targetX = right
			if p.x-left > right-p.x {
				p.targetX = left
			}
		}
	}

	if p.mode != "walk" {
		p.change("walk", 0)
	}
	if p.targetX != p.x {
		p.mirror = p.targetX < p.x
		p.x = approach(p.x, p.targetX, .67*float64(side)*dt)
	}
	if p.x == p.targetX {
		p.change("sit", 1.8+2.7*random())
	}
}
