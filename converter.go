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
	s.dirty = true
	return c
}

func (c *Converter) SetRatio(ratio float64) {
	if math.Abs(c.Ratio-ratio) > rateEps {
		c.Ratio = ratio
		c.sim.dirty = true
	}
}
