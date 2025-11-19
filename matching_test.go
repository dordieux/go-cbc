package cbc

import (
	"testing"
)

// TestSimpleMatching tests a basic matching problem
func TestSimpleMatching(t *testing.T) {
	problem := NewProblem()
	defer problem.Close()

	// Binary variables for matching
	match1 := problem.AddIntegerVariable("match1", 0, 1)
	match2 := problem.AddIntegerVariable("match2", 0, 1)

	// Objective: maximize total value
	problem.SetObjective(map[*Variable]float64{
		match1: 10.0,
		match2: 15.0,
	}, Maximize)

	// Constraint: can only match one
	problem.AddConstraintLe(map[*Variable]float64{
		match1: 1.0,
		match2: 1.0,
	}, 1)

	solution, err := problem.Solve()
	if err != nil {
		t.Fatalf("Failed to solve: %v", err)
	}

	if solution.Status != Optimal {
		t.Errorf("Expected optimal solution, got %v", solution.Status)
	}

	// Should select match2 (higher value)
	if solution.Variables["match2"] < 0.5 {
		t.Error("Expected match2 to be selected")
	}
	if solution.Variables["match1"] > 0.5 {
		t.Error("Expected match1 not to be selected")
	}
}

// TestResourceAllocation tests basic resource allocation with limits
func TestResourceAllocation(t *testing.T) {
	problem := NewProblem()
	defer problem.Close()

	// Variables for resource allocation
	x1 := problem.AddContinuousVariable("x1", 0, 100)
	x2 := problem.AddContinuousVariable("x2", 0, 100)

	// Objective: maximize total output
	problem.SetObjective(map[*Variable]float64{
		x1: 3.0,
		x2: 2.0,
	}, Maximize)

	// Resource constraint
	problem.AddConstraintLe(map[*Variable]float64{
		x1: 1.0,
		x2: 1.0,
	}, 100)

	solution, err := problem.Solve()
	if err != nil {
		t.Fatalf("Failed to solve: %v", err)
	}

	if solution.Status != Optimal {
		t.Errorf("Expected optimal solution, got %v", solution.Status)
	}

	// Check resource constraint is respected
	total := solution.Variables["x1"] + solution.Variables["x2"]
	if total > 100.01 {
		t.Errorf("Resource constraint violated: %.2f > 100", total)
	}
}
