package drs

import (
	"math"
	"time"

	"github.com/JensRantil/steps"
)

type CrossingDirection int

const (
	Rising CrossingDirection = iota
	Falling
)

type ThresholdRule struct {
	Level             float64
	CrossingDirection CrossingDirection
	Default           bool
	Action            func(b *Buffer)
}

type Buffer struct {
	baseNode
	Level            float64
	Capacity         float64
	lastUpdate       time.Time
	boundaryEventID  steps.EventID
	hasBoundaryEvent bool
	rules            []ThresholdRule
}

func (s *Simulation) NewBuffer(name string, capacity, level float64) *Buffer {
	id := s.getNextID()
	b := &Buffer{
		baseNode:   newBaseNode(id, name, s),
		Level:      level,
		Capacity:   capacity,
		lastUpdate: s.Now,
	}

	// Add default propagation rules
	// Default: If level is 0, output is minimized to equal at most input
	// Default: If level is full, input is minimized to equal at most output
	if s.flowMode == ModePropagate {
		b.rules = append(b.rules, ThresholdRule{
			Level:             0,
			CrossingDirection: Falling,
			Default:           true,
			Action: func(buf *Buffer) {
				buf.Propagate(Forward)
			},
		})

		if b.Capacity != math.Inf(1) {
			b.rules = append(b.rules, ThresholdRule{
				Level:             capacity,
				CrossingDirection: Rising,
				Default:           true,
				Action: func(buf *Buffer) {
					buf.Propagate(Backward)
				},
			})
		}
	}

	s.nodes[id] = b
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

func (b *Buffer) GetDesiredInputRate() float64 {
	b.UpdateLevel()
	if b.Level >= b.Capacity-levelEps {
		return b.GetTotalOutputRate()
	} else {
		return math.Inf(1)
	}
}

func (b *Buffer) GetDesiredOutputRate() float64 {
	b.UpdateLevel()
	if b.Level <= levelEps {
		return b.GetTotalInputRate()
	} else {
		return math.Inf(1)
	}
}

func (b *Buffer) AddThresholdRule(level float64, dir CrossingDirection, action func(b *Buffer)) {
	b.rules = append(b.rules, ThresholdRule{
		Level:             level,
		CrossingDirection: dir,
		Default:           false,
		Action:            action,
	})
	b.scheduleBoundaryEvent()
}

func (b *Buffer) Propagate(direction PropagationDirection) {
	b.UpdateLevel()
	if direction == Forward && b.Level <= levelEps {
		target := b.GetTotalInputRate()
		for output, cur := range b.outputs {
			if math.Abs(cur-target) > rateEps {
				b.sim.SetFlow(b.id, output, target)
			}
		}
	} else if direction == Backward && b.Level >= b.Capacity-levelEps {
		target := b.GetTotalOutputRate()
		for input, cur := range b.inputs {
			if math.Abs(cur-target) > rateEps {
				b.sim.SetFlow(input, b.id, target)
			}
		}
	}

	b.scheduleBoundaryEvent()
}

func (b *Buffer) scheduleBoundaryEvent() {
	if b.hasBoundaryEvent {
		b.sim.Cancel(b.boundaryEventID)
		b.hasBoundaryEvent = false
	}

	netRate := b.GetTotalInputRate() - b.GetTotalOutputRate()
	if math.Abs(netRate) <= rateEps {
		return
	}

	dir := Falling
	if netRate > 0 {
		dir = Rising
	}
	nextDt := math.Inf(1)

	for _, r := range b.rules {
		if r.CrossingDirection != dir {
			continue
		}
		if dir == Rising && r.Level > b.Level+levelEps {
			if dt := (r.Level - b.Level) / netRate; dt < nextDt {
				nextDt = dt
			}
		} else if dir == Falling && r.Level < b.Level-levelEps {
			if dt := (b.Level - r.Level) / (-netRate); dt < nextDt {
				nextDt = dt
			}
		}
	}

	if math.IsInf(nextDt, 1) {
		return
	}

	delay := time.Duration(nextDt * float64(time.Second))
	b.boundaryEventID = b.sim.Schedule(steps.Event{
		When: b.sim.Now.Add(delay),
		Action: func(s *steps.Simulation) {
			b.hasBoundaryEvent = false
			b.onBoundaryReached(dir)
		},
	})
	b.hasBoundaryEvent = true
}

func (b *Buffer) onBoundaryReached(dir CrossingDirection) {
	b.UpdateLevel()

	var custom, defaults []func(*Buffer)
	for _, r := range b.rules {
		if r.CrossingDirection == dir && math.Abs(b.Level-r.Level) <= levelEps {
			if r.Default {
				defaults = append(defaults, r.Action)
			} else {
				custom = append(custom, r.Action)
			}
		}
	}

	toRun := custom
	if len(toRun) == 0 {
		toRun = defaults
	}
	for _, action := range toRun {
		action(b)
	}
}
