package drs

import (
	"math"
	"time"

	"github.com/JensRantil/steps"
	"github.com/charmbracelet/log"
)

type FlowMode int

// Propagate mode occurs when every node has in-degree 1 and out-degree 1
// Otherwise, LP mode used
const (
	ModePropagate FlowMode = iota
	ModeLP
)

type Simulation struct {
	*steps.Simulation
	nextUnitID UnitID
	nodes      map[UnitID]Node
	flowMode   FlowMode
}

func NewSimulation() *Simulation {
	s := steps.NewSimulation()
	return &Simulation{
		Simulation: s,
		nodes:      make(map[UnitID]Node),
	}
}

func (s *Simulation) getNextID() UnitID {
	s.nextUnitID++
	return s.nextUnitID
}

func (s *Simulation) RunFor(d time.Duration) {
	until := s.Now.Add(d)
	s.RunUntil(until)
	if until.After(s.Now) {
		s.Now = until
	}
}

func (s *Simulation) SetFlow(fromID UnitID, toID UnitID, rate float64) {
	from, hasFrom := s.nodes[fromID]
	to, hasTo := s.nodes[toID]

	if !hasFrom {
		log.Fatalf("Node %d does not exist in simulation", fromID)
	}

	if !hasTo {
		log.Fatalf("Node %d does not exist in simulation", toID)
	}

	rateChange := false
	if math.Abs(from.GetOutputs()[toID]-rate) > rateEps {
		rateChange = true
	} else if math.Abs(to.GetInputs()[fromID]-rate) > rateEps {
		rateChange = true
	}

	if !rateChange {
		return
	}

	from.SetOutput(toID, rate)
	to.SetInput(fromID, rate)

	if s.flowMode == ModePropagate {
		from.Propagate(Backward)
		to.Propagate(Forward)
	}
}

func (s *Simulation) Connect(from, to Node) {
	from.SetOutput(to.GetID(), 0)
	to.SetInput(from.GetID(), 0)
}

func (s *Simulation) SetNominalRate(c *Constraint, nominalRate float64) {
	if math.Abs(c.NominalRate-nominalRate) > rateEps {
		c.SetNominalRate(nominalRate)

		if s.flowMode == ModePropagate {
			c.Propagate(Forward)
			c.Propagate(Backward)
		}
	}
}

func (s *Simulation) SetRatio(c *Converter, ratio float64) {
	if math.Abs(c.Ratio-ratio) > rateEps {
		c.SetRatio(ratio)

		if s.flowMode == ModePropagate {
			c.Propagate(Forward)
			c.Propagate(Backward)
		}
	}
}
