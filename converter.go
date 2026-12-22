package drs

import "math"

// Converter transforms flow between units of measure
// Converter has no capacity and output flow = input flow * ratio
type Converter struct {
	baseNode
	Ratio float64
}

func (s *Simulation) NewConverter(name string, ratio float64) *Converter {
	id := s.getNextID()
	c := &Converter{
		baseNode: newBaseNode(id, name, s),
		Ratio:    ratio,
	}
	s.nodes[id] = c
	return c
}

func (c *Converter) SetRatio(ratio float64) {
	if math.Abs(c.Ratio-ratio) <= rateEps {
		return
	}

	c.Ratio = ratio

	if c.sim.flowMode == ModePropagate {
		c.Propagate(Forward)
		c.Propagate(Backward)
	}
}

func (c *Converter) GetDesiredInputRate() float64 {
	if c.Ratio <= rateEps {
		return 0
	}
	return c.GetTotalOutputRate() / c.Ratio
}

func (c *Converter) GetDesiredOutputRate() float64 {
	return c.GetTotalInputRate() * c.Ratio
}

func (c *Converter) Propagate(direction PropagationDirection) {
	var target float64
	if direction == Forward {
		target = c.GetTotalInputRate() * c.Ratio
		for output, cur := range c.outputs {
			if math.Abs(cur-target) > rateEps {
				c.sim.SetFlow(c.id, output, target)
			}
		}
	} else {
		if c.Ratio > rateEps {
			target = c.GetTotalOutputRate() / c.Ratio
		}
		for input, cur := range c.inputs {
			if math.Abs(cur-target) > rateEps {
				c.sim.SetFlow(input, c.id, target)
			}
		}
	}
}
