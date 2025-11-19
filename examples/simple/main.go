package main

import (
	"fmt"
	"log"

	cbc "github.com/dordieux/go-cbc"
)

func main() {
	fmt.Println("=== Simple CBC Example ===")
	fmt.Println("Maximize: 3x + 2y")
	fmt.Println("Subject to:")
	fmt.Println("  x + y <= 50")
	fmt.Println("  2x + y <= 80")
	fmt.Println("  x >= 0, y >= 0")
	fmt.Println("  x, y are integers")
	fmt.Println()

	// Create a new problem
	problem := cbc.NewProblem()
	defer problem.Close()

	// Add variables
	x := problem.AddIntegerVariable("x", 0, 100)
	y := problem.AddIntegerVariable("y", 0, 100)

	// Set objective: maximize 3x + 2y
	problem.SetObjective(map[*cbc.Variable]float64{
		x: 3.0,
		y: 2.0,
	}, cbc.Maximize)

	// Add constraints
	// x + y <= 50
	problem.AddConstraintLe(map[*cbc.Variable]float64{
		x: 1.0,
		y: 1.0,
	}, 50)

	// 2x + y <= 80
	problem.AddConstraintLe(map[*cbc.Variable]float64{
		x: 2.0,
		y: 1.0,
	}, 80)

	// Solve
	solution, err := problem.Solve()
	if err != nil {
		log.Fatal(err)
	}

	// Display results
	fmt.Printf("Solution Status: %s\n", solution.Status)
	fmt.Printf("Objective Value: %.2f\n", solution.Objective)
	fmt.Printf("x = %.2f\n", solution.Variables["x"])
	fmt.Printf("y = %.2f\n", solution.Variables["y"])

	// Verify constraints
	xVal := solution.Variables["x"]
	yVal := solution.Variables["y"]
	fmt.Printf("\nConstraint verification:\n")
	fmt.Printf("  x + y = %.2f <= 50: %v\n", xVal+yVal, xVal+yVal <= 50)
	fmt.Printf("  2x + y = %.2f <= 80: %v\n", 2*xVal+yVal, 2*xVal+yVal <= 80)
}
