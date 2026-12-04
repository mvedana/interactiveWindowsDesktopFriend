//go:build windows

package pet

import (
	"math"
	"math/rand"
)

// Coordinates track the center of the sprite horizontally and its feet vertically.
type motion struct {
	x, y             float64
	vx, vy           float64
	targetX, targetY float64
	side             int
	area             rect
	mode             string
	elapsed, until   float64
	mirror           bool
	followMouse      bool
	extra            bool
	human            bool
	sleepOnArrival   bool
}

func bounded(value, low, high float64) float64 {
	if low > high {
		return (low + high) / 2
	}
	return min(max(value, low), high)
}

func (m *motion) left() float64    { return float64(m.area.Left) + float64(m.side)/2 }
func (m *motion) right() float64   { return float64(m.area.Right) - float64(m.side)/2 }
func (m *motion) floor() float64   { return float64(m.area.Bottom) }
func (m *motion) ceiling() float64 { return min(m.floor(), float64(m.area.Top)+0.94*float64(m.side)) }

func (m *motion) pinToFloor() {
	m.y, m.targetY, m.vy = m.floor(), m.floor(), 0
}

func (m *motion) setVerticalMovement(enabled bool) {
	m.extra = enabled
	if !enabled {
		m.pinToFloor()
	}
}

func (m *motion) change(mode string, duration float64) {
	m.mode, m.elapsed, m.until = mode, 0, duration
}

func (m *motion) choose(random func() float64) {
	choice := random()
	m.sleepOnArrival = false
	switch {
	case choice < .44:
		m.targetX = m.left() + random()*(m.right()-m.left())
		if math.Abs(m.targetX-m.x) < .6*float64(m.side) {
			m.targetX = bounded(m.x+1.5*float64(m.side), m.left(), m.right())
		}
		m.targetY = m.floor()
		if m.extra && random() < .22 {
			m.targetY = m.ceiling() + random()*(m.floor()-m.ceiling())
		}
		m.change("walk", 4+8*random())
		if choice >= .32 {
			m.change("run", 1.5+2.3*random())
		}
	case choice < .57:
		m.change("idle", 3+5*random())
	case choice < .70:
		m.change("sit", 3+4*random())
	case choice < .79:
		m.change("play", 1.9)
	case choice < .86:
		m.change("stretch", 2+2*random())
	case choice < .92:
		m.change("jump", .8)
	case math.Abs(m.y-m.floor()) > 4:
		m.targetX, m.targetY = bounded(m.x, m.left(), m.right()), m.floor()
		m.sleepOnArrival = true
		m.change("walk", 30)
	default:
		m.change("sleep", 16+29*random())
	}
}

func approach(value, target, amount float64) float64 {
	if value < target {
		return min(value+amount, target)
	}
	return max(value-amount, target)
}

func (m *motion) step(dt float64, cursor point, cursorOK bool, cursorArea func(point) rect, random func() float64) {
	if !m.extra {
		m.pinToFloor()
	}
	dt = bounded(dt, 0, .075)
	m.elapsed += dt
	gesture := m.mode == "jump" || m.mode == "play" || m.mode == "stretch"
	spriteSize := float64(m.side)
	following := m.followMouse
	if cursorOK && following && !gesture && m.mode != "sleep" {
		m.area = cursorArea(cursor)
		delta := float64(cursor.X) - m.x
		travel := math.Copysign(max(0, math.Abs(delta)-.72*spriteSize), delta)
		m.targetX = bounded(m.x+travel, m.left(), m.right())
		if m.extra {
			m.targetY = bounded(float64(cursor.Y)+.55*spriteSize, m.ceiling(), m.floor())
		} else {
			m.pinToFloor()
		}
		m.sleepOnArrival = false
		want := "idle"
		if math.Hypot(m.targetX-m.x, m.targetY-m.y) > .35*spriteSize {
			want = "run"
		}
		if m.mode != want {
			m.change(want, .5)
		}
	}

	targetVX, targetVY, acceleration := 0.0, 0.0, 5*spriteSize
	if m.mode == "walk" || m.mode == "run" {
		dx, dy := m.targetX-m.x, m.targetY-m.y
		distance := math.Hypot(dx, dy)
		acceleration = 4 * spriteSize
		if distance > 2 {
			speed := .67 * spriteSize
			if m.mode == "run" {
				speed = 1.65 * spriteSize
			}
			speed = min(speed, 4*distance)
			targetVX, targetVY = dx/distance*speed, dy/distance*speed
		} else if m.sleepOnArrival {
			m.sleepOnArrival = false
			m.change("sleep", 16+29*random())
		} else if !following {
			m.change("idle", .8+1.7*random())
		} else if !cursorOK {
			m.change("idle", .5)
		}
	}
	m.vx = approach(m.vx, targetVX, acceleration*dt)
	m.vy = approach(m.vy, targetVY, acceleration*dt)
	if math.Abs(m.vx) > 6 {
		m.mirror = m.vx < 0
	}
	m.x = bounded(m.x+m.vx*dt, m.left(), m.right())
	m.y = bounded(m.y+m.vy*dt, m.ceiling(), m.floor())

	if m.elapsed >= m.until {
		switch {
		case following && gesture:
			m.change("idle", .5)
		case following && m.mode != "sleep":
		case m.sleepOnArrival && math.Abs(m.y-m.floor()) > 4:
			m.until = m.elapsed + 3
		default:
			m.choose(random)
		}
	}
}

func (m *motion) react() {
	m.sleepOnArrival = false
	m.vx, m.vy = 0, 0
	if m.human {
		m.change("play", 2.4)
		return
	}
	switch rand.Intn(4) {
	case 0:
		m.change("jump", .85)
	case 1:
		m.change("stretch", 2.4)
	case 2:
		m.change("play", 1.9)
	default:
		m.change("sit", 3)
	}
}

func poseAt(elapsed, first, second, third float64) int {
	switch {
	case elapsed < first:
		return 0
	case elapsed < second:
		return 1
	case elapsed < third:
		return 2
	default:
		return 3
	}
}

func (m *motion) animation() int {
	t := m.elapsed
	switch m.mode {
	case "idle":
		return poseAt(math.Mod(t, 3.3), 2.65, 2.8, 2.95)
	case "walk":
		return int(t/.145) % 4
	case "run":
		return int(t/.092) % 4
	case "sit":
		if m.human {
			if t < .55 {
				return poseAt(t, .25, .55, .55)
			}
			if math.Mod(t, 3.8) > 3.5 {
				return 3
			}
			return 2
		}
		return poseAt(math.Mod(t, 3.5), 1.6, 2.9, 3.05)
	case "sleep":
		if m.human {
			return poseAt(t, .45, .90, 1.4)
		}
		if t < .8 {
			return poseAt(t, .4, .8, .8)
		}
		return 2 + int((t-.8)/.85)%2
	case "jump":
		return min(3, int(t/.2))
	case "stretch":
		if m.human {
			return min(3, int(t/.35))
		}
		return int(t/.26) % 4
	case "play":
		return min(3, int(t/.46))
	default:
		return 0
	}
}
