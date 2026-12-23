package drs

import (
	"math"
	"time"
)

type CrossingDirection int

const (
	Rising CrossingDirection = iota
	Falling
)

type ThresholdRule struct {
	Level             float64
	CrossingDirection CrossingDirection
	Action            func(b *Buffer)
}

type Buffer struct {
	baseNode
	Level      float64
	Capacity   float64
	lastUpdate time.Time
	rules      []ThresholdRule
}

func (s *Simulation) NewBuffer(name string, capacity, level float64) *Buffer {
	id := s.getNextID()
	b := &Buffer{
		baseNode:   newBaseNode(id, name, s),
		Level:      level,
		Capacity:   capacity,
		lastUpdate: s.Now,
	}
	s.nodes[id] = b
	s.dirty = true
	return b
}

func (b *Buffer) GetLevel() float64 {
	b.UpdateLevel()
	return b.Level
}

func (b *Buffer) UpdateLevel() {
	dt := b.sim.Now.Sub(b.lastUpdate).Seconds()
	if dt <= 0 {
		return
	}

	netRate := b.GetTotalInputRate() - b.GetTotalOutputRate()
	b.Level += netRate * dt
	b.lastUpdate = b.sim.Now

	if b.Level <= levelEps {
		b.Level = 0
	} else if b.Level >= b.Capacity-levelEps {
		b.Level = b.Capacity
	}
}

func (b *Buffer) AddThresholdRule(level float64, dir CrossingDirection, action func(b *Buffer)) {
	b.rules = append(b.rules, ThresholdRule{
		Level:             level,
		CrossingDirection: dir,
		Action:            action,
	})
	b.sim.dirty = true
}

func (b *Buffer) nextCrossing() (dt float64, dir CrossingDirection, rules []ThresholdRule, ok bool) {
	netRate := b.GetTotalInputRate() - b.GetTotalOutputRate()
	if math.Abs(netRate) <= rateEps {
		return 0, Rising, nil, false
	}

	dir = Falling
	boundary := 0.0
	if netRate > 0 {
		dir = Rising
		boundary = b.Capacity
	}

	// Start with the built-in physical boundary.
	dt = math.Inf(1)
	delta := boundary - b.Level
	if (dir == Rising && delta > levelEps) || (dir == Falling && delta < -levelEps) {
		dt = delta / netRate
	}

	// Check custom threshold rules.
	for i := range b.rules {
		r := &b.rules[i]
		if r.CrossingDirection != dir {
			continue
		}
		delta := r.Level - b.Level
		if (dir == Rising && delta <= levelEps) || (dir == Falling && delta >= -levelEps) {
			continue
		}
		t := delta / netRate
		if t < dt-timeEps {
			dt = t
			rules = append(rules[:0], *r)
		} else if math.Abs(t-dt) <= timeEps {
			rules = append(rules, *r)
		}
	}

	if math.IsInf(dt, 1) {
		return 0, dir, nil, false
	}
	return dt, dir, rules, true
}
