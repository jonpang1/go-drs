package drs

type (
	UnitID               int
	PropagationDirection int
)

const (
	Forward PropagationDirection = iota
	Backward
	rateEps  = 1e-9
	levelEps = 1e-9
)

type Node interface {
	GetID() UnitID
	GetName() string

	GetTotalInputRate() float64
	GetTotalOutputRate() float64
	GetDesiredInputRate() float64
	GetDesiredOutputRate() float64

	SetInput(src UnitID, rate float64)
	SetOutput(src UnitID, rate float64)

	GetInputs() map[UnitID]float64
	GetOutputs() map[UnitID]float64

	Propagate(PropagationDirection)
}

type baseNode struct {
	id      UnitID
	name    string
	sim     *Simulation
	inputs  map[UnitID]float64
	outputs map[UnitID]float64
}

func newBaseNode(id UnitID, name string, sim *Simulation) baseNode {
	return baseNode{
		id:      id,
		name:    name,
		sim:     sim,
		inputs:  make(map[UnitID]float64),
		outputs: make(map[UnitID]float64),
	}
}

func (b *baseNode) GetID() UnitID {
	return b.id
}

func (b *baseNode) GetName() string {
	return b.name
}

func (b *baseNode) GetTotalInputRate() float64 {
	totalInputRate := 0.0
	for _, rate := range b.inputs {
		totalInputRate += rate
	}
	return totalInputRate
}

func (b *baseNode) GetTotalOutputRate() float64 {
	totalOutputRate := 0.0
	for _, rate := range b.outputs {
		totalOutputRate += rate
	}
	return totalOutputRate
}

func (b *baseNode) SetInput(src UnitID, rate float64) {
	b.inputs[src] = rate
}

func (b *baseNode) SetOutput(sink UnitID, rate float64) {
	b.outputs[sink] = rate
}

func (b *baseNode) GetInputs() map[UnitID]float64 {
	return b.inputs
}

func (b *baseNode) GetOutputs() map[UnitID]float64 {
	return b.outputs
}

func (b *baseNode) GetInputIDs() []UnitID {
	inputs := make([]UnitID, 0, len(b.inputs))
	for input := range b.inputs {
		inputs = append(inputs, input)
	}
	return inputs
}

func (b *baseNode) GetOutputIDs() []UnitID {
	outputs := make([]UnitID, 0, len(b.outputs))
	for output := range b.outputs {
		outputs = append(outputs, output)
	}
	return outputs
}
