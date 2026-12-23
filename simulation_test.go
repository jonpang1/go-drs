package drs

import (
	"fmt"
	"math"
	"testing"
	"time"
)

const eps = 1e-6

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) <= eps
}

func ExampleSimulation() {
	sim := NewSimulation()

	source := sim.NewConstraint("source stream", 100)
	tank := sim.NewBuffer("Tank", 100, 0)
	output := sim.NewConstraint("Output stream", 100)

	sim.Connect(source, tank)
	sim.Connect(tank, output)

	sim.SetFlow(source.GetID(), tank.GetID(), 10)
	sim.SetFlow(tank.GetID(), output.GetID(), 5)

	sim.RunFor(10 * time.Second)
	fmt.Println("Tank level:", tank.GetLevel())
}

func TestBasicFillAndDrain(t *testing.T) {
	sim := NewSimulation()

	source := sim.NewConstraint("Source", 100)
	tank := sim.NewBuffer("Tank", 100, 0)
	output := sim.NewConstraint("Sink", 100)

	sim.Connect(source, tank)
	sim.Connect(tank, output)

	// Override the default full rule (which throttles input to match output)
	// with a custom shutoff rule
	tank.AddThresholdRule(100, Rising, func(b *Buffer) {
		sim.SetFlow(source.GetID(), b.GetID(), 0)
	})

	sim.SetFlow(source.GetID(), tank.GetID(), 10)
	sim.SetFlow(tank.GetID(), output.GetID(), 5)

	// Tank fills at +5/s -> should hit 50 in 10 seconds
	sim.RunFor(10 * time.Second)
	if got, want := tank.GetLevel(), 50.0; !almostEqual(got, want) {
		t.Errorf("t=10s: expected tank level %.6f, got %.6f", want, got)
	}

	// Tank should hit 100 in 10 seconds and trigger the shutoff rule
	sim.RunFor(10 * time.Second)
	if got, want := tank.GetLevel(), 100.0; !almostEqual(got, want) {
		t.Errorf("t=20s: expected tank level %.6f, got %.6f", want, got)
	}
	if got, want := tank.inputs[source.GetID()], 0.0; !almostEqual(got, want) {
		t.Errorf("t=20s: expected input flow rate %.6f, got %.6f", want, got)
	}

	// Tank drains at -5/s -> should hit 50 in 10 seconds
	sim.RunFor(10 * time.Second)
	if got, want := tank.GetLevel(), 50.0; !almostEqual(got, want) {
		t.Errorf("t=30s: expected tank level %.6f, got %.6f", want, got)
	}

	// Tank should hit 0 in 10 seconds
	sim.RunFor(10 * time.Second)
	if got, want := tank.GetLevel(), 0.0; !almostEqual(got, want) {
		t.Errorf("t=40s: expected tank level %.6f, got %.6f", want, got)
	}
}

func TestStopsAtCapacity(t *testing.T) {
	sim := NewSimulation()

	source := sim.NewConstraint("Source", 1000)
	tank := sim.NewBuffer("Tank", 100, 80)

	// Tank should hit 100 in 4 seconds and shut off inflow from source.
	sim.SetFlow(source.GetID(), tank.GetID(), 5.0)
	sim.RunFor(20 * time.Second)

	if got, want := tank.GetLevel(), 100.0; !almostEqual(got, want) {
		t.Fatalf("tank level = %.6f, want %.6f (should stop at capacity)", got, want)
	}
	if got := tank.GetTotalInputRate(); !almostEqual(got, 0) {
		t.Fatalf("tank source rate = %.6f, want 0", got)
	}
	if got := source.GetTotalOutputRate(); !almostEqual(got, 0) {
		t.Fatalf("source output rate = %.6f, want 0", got)
	}
	// Key should still exist with a 0 rate.
	if _, exists := tank.inputs[source.GetID()]; !exists {
		t.Fatalf("expected source.GetID() %d to remain in tank.inputs map", source.GetID())
	}
}

func TestStopsAtEmpty(t *testing.T) {
	sim := NewSimulation()

	tank := sim.NewBuffer("Tank", 100, 30)
	sink := sim.NewConstraint("Sink", 100)

	// Tank should hit 0 in 6 seconds and shut off outflow to sink.
	sim.SetFlow(tank.GetID(), sink.GetID(), 5.0)
	sim.RunFor(20 * time.Second)

	if got, want := tank.GetLevel(), 0.0; !almostEqual(got, want) {
		t.Fatalf("tank level = %.6f, want %.6f (should stop at empty)", got, want)
	}
	if got := tank.GetTotalOutputRate(); !almostEqual(got, 0) {
		t.Fatalf("tank output rate = %.6f, want 0", got)
	}
}

func TestCustomControlRule(t *testing.T) {
	sim := NewSimulation()

	source := sim.NewConstraint("Source", 1000)
	tank := sim.NewBuffer("Tank", 100, 50)
	sink := sim.NewConstraint("Sink", 1000)
	triggered := false

	// When level falls to 20, turn on refill from source at 10 units/sec.
	tank.AddThresholdRule(20, Falling, func(b *Buffer) {
		triggered = true
		sim.SetFlow(source.GetID(), b.GetID(), 10.0)
	})

	// Drain at 5 units/sec: hits 20 at t=6s, then net becomes +5 units/sec.
	sim.SetFlow(tank.GetID(), sink.GetID(), 5.0)
	sim.RunFor(10 * time.Second) // 4s remaining at +5 => 20 + 20 = 40

	if !triggered {
		t.Fatalf("expected falling rule at level 20 to trigger")
	}
	if got, want := tank.GetLevel(), 40.0; !almostEqual(got, want) {
		t.Fatalf("tank level = %.6f, want %.6f", got, want)
	}
}
