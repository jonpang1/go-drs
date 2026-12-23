package drs

import (
	"time"

	"github.com/JensRantil/steps"
)

type FlowMode int

type Simulation struct {
	*steps.Simulation
	nextUnitID UnitID
	nodes      map[UnitID]Node
	dirty      bool

	hasBoundaryEvent    bool
	nextBoundaryEventID steps.EventID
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

func (s *Simulation) Connect(from, to Node) {
	from.SetOutput(to.GetID(), 0)
	to.SetInput(from.GetID(), 0)
	s.dirty = true
}

func (s *Simulation) RunUntil(until time.Time) error {
	if s.dirty {
		if err := s.ResolveFlows(); err != nil {
			return err
		}
	}
	s.Simulation.RunUntil(until)
	if until.After(s.Now) {
		s.Now = until
	}
	return nil
}

func (s *Simulation) RunUntilDone() error {
	if s.dirty {
		if err := s.ResolveFlows(); err != nil {
			return err
		}
	}
	s.Simulation.RunUntilDone()
	return nil
}

func (s *Simulation) RunFor(d time.Duration) error {
	return s.RunUntil(s.Now.Add(d))
}

// Resolve flows is called every time a boundary event is reached as determined by the buffer rules or physical constraints
// It then uses the rules, nominal rates, and converter ratios to determine each edge's flow
func (s *Simulation) ResolveFlows() error {
	if !s.dirty {
		return nil
	}

	// Update all levels
	for _, node := range s.nodes {
		if b, ok := node.(*Buffer); ok {
			b.UpdateLevel()
		}
	}

	// Sort nodes in topological order

	s.scheduleNextBoundary()
	s.dirty = false
	return nil
}

func (s *Simulation) scheduleNextBoundary() {
	if s.hasBoundaryEvent {
		s.Cancel(s.nextBoundaryEventID)
		s.hasBoundaryEvent = false
	}
}
