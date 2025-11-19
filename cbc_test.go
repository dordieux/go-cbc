package cbc

import (
	"math"
	"testing"
)

func TestSimpleProblem(t *testing.T) {
	// Maximize: 3x + 2y
	// Subject to:
	//   x + y <= 50
	//   x, y >= 0
	//   x, y integers

	problem := NewProblem()
	defer problem.Close()

	x := problem.AddIntegerVariable("x", 0, 100)
	y := problem.AddIntegerVariable("y", 0, 100)

	problem.SetObjective(map[*Variable]float64{
		x: 3.0,
		y: 2.0,
	}, Maximize)

	problem.AddConstraintLe(map[*Variable]float64{
		x: 1.0,
		y: 1.0,
	}, 50)

	solution, err := problem.Solve()
	if err != nil {
		t.Fatalf("Failed to solve: %v", err)
	}

	if solution.Status != Optimal {
		t.Errorf("Expected optimal solution, got %v", solution.Status)
	}

	// The optimal solution should be x=50, y=0 with objective value 150
	if math.Abs(solution.Variables["x"]-50) > 0.01 {
		t.Errorf("Expected x=50, got x=%.2f", solution.Variables["x"])
	}

	if math.Abs(solution.Variables["y"]-0) > 0.01 {
		t.Errorf("Expected y=0, got y=%.2f", solution.Variables["y"])
	}

	if math.Abs(solution.Objective-150) > 0.01 {
		t.Errorf("Expected objective=150, got %.2f", solution.Objective)
	}
}

func TestInfeasibleProblem(t *testing.T) {
	// Create an infeasible problem
	// x >= 10
	// x <= 5
	problem := NewProblem()
	defer problem.Close()

	x := problem.AddContinuousVariable("x", 10, 5) // Lower > Upper

	problem.SetObjective(map[*Variable]float64{
		x: 1.0,
	}, Minimize)

	solution, err := problem.Solve()
	if err != nil {
		// This is expected for infeasible problems
		t.Logf("Solve returned error as expected: %v", err)
	}

	if solution == nil {
		t.Fatal("Solution should not be nil even for infeasible problems")
	}

	if solution.Status != Infeasible && solution.Status != Error {
		t.Errorf("Expected infeasible or error status, got %v", solution.Status)
	}
}

func TestMixedIntegerProblem(t *testing.T) {
	// Mixed integer problem
	// Maximize: 2x + 3y
	// Subject to:
	//   x + 2y <= 10
	//   x continuous, y integer

	problem := NewProblem()
	defer problem.Close()

	x := problem.AddContinuousVariable("x", 0, 10)
	y := problem.AddIntegerVariable("y", 0, 10)

	problem.SetObjective(map[*Variable]float64{
		x: 2.0,
		y: 3.0,
	}, Maximize)

	problem.AddConstraintLe(map[*Variable]float64{
		x: 1.0,
		y: 2.0,
	}, 10)

	solution, err := problem.Solve()
	if err != nil {
		t.Fatalf("Failed to solve: %v", err)
	}

	if solution.Status != Optimal {
		t.Errorf("Expected optimal solution, got %v", solution.Status)
	}

	// Check that y is integer
	yVal := solution.Variables["y"]
	if math.Abs(yVal-math.Round(yVal)) > 0.01 {
		t.Errorf("Expected y to be integer, got %.2f", yVal)
	}

	// Check constraint satisfaction
	xVal := solution.Variables["x"]
	if xVal+2*yVal > 10.01 {
		t.Errorf("Constraint violated: x + 2y = %.2f > 10", xVal+2*yVal)
	}
}

func TestEqualityConstraint(t *testing.T) {
	// Test equality constraint
	// Minimize: x + y
	// Subject to:
	//   x + y = 10
	//   x, y >= 0

	problem := NewProblem()
	defer problem.Close()

	x := problem.AddContinuousVariable("x", 0, 100)
	y := problem.AddContinuousVariable("y", 0, 100)

	problem.SetObjective(map[*Variable]float64{
		x: 1.0,
		y: 1.0,
	}, Minimize)

	problem.AddConstraintEq(map[*Variable]float64{
		x: 1.0,
		y: 1.0,
	}, 10)

	solution, err := problem.Solve()
	if err != nil {
		t.Fatalf("Failed to solve: %v", err)
	}

	if solution.Status != Optimal {
		t.Errorf("Expected optimal solution, got %v", solution.Status)
	}

	// Check that x + y = 10
	xVal := solution.Variables["x"]
	yVal := solution.Variables["y"]
	if math.Abs(xVal+yVal-10) > 0.01 {
		t.Errorf("Expected x + y = 10, got %.2f", xVal+yVal)
	}

	// Objective should be 10
	if math.Abs(solution.Objective-10) > 0.01 {
		t.Errorf("Expected objective=10, got %.2f", solution.Objective)
	}
}
