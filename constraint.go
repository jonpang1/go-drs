package drs

import "math"

type Constraint struct {
	baseNode
	NominalRate float64
}

func (s *Simulation) NewConstraint(name string, nominalRate float64) *Constraint {
	id := s.getNextID()
	c := &Constraint{
		baseNode:    newBaseNode(id, name, s),
		NominalRate: nominalRate,
	}
	s.nodes[id] = c
	return c
}

func (c *Constraint) GetDesiredInputRate() float64 {
	return c.NominalRate
}

func (c *Constraint) GetDesiredOutputRate() float64 {
	return c.NominalRate
}

func (c *Constraint) SetNominalRate(nominalRate float64) {
	if math.Abs(c.NominalRate-nominalRate) > rateEps {
		c.NominalRate = nominalRate
	}
}

func (c *Constraint) Propagate(direction PropagationDirection) {
	if direction == Forward {
		target := math.Min(c.GetTotalInputRate(), c.NominalRate)
		for output, cur := range c.outputs {
			if math.Abs(cur-target) > rateEps {
				c.sim.SetFlow(c.id, output, target)
			}
		}
	} else {
		target := math.Min(c.GetTotalOutputRate(), c.NominalRate)
		for input, cur := range c.inputs {
			if math.Abs(cur-target) > rateEps {
				c.sim.SetFlow(input, c.id, target)
			}
		}
	}
}
