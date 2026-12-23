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
	s.dirty = true
	return c
}

func (c *Constraint) SetNominalRate(nominalRate float64) {
	if math.Abs(c.NominalRate-nominalRate) > rateEps {
		c.NominalRate = nominalRate
		c.sim.dirty = true
	}
}
