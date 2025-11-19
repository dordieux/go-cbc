package main

import (
	"fmt"
	"log"

	cbc "github.com/dordieux/go-cbc"
)

func main() {
	fmt.Println("=== Knapsack Problem Example ===")
	fmt.Println("Items with value and weight:")

	// Item data
	items := []struct {
		name   string
		value  float64
		weight float64
	}{
		{"Item A", 60, 10},
		{"Item B", 100, 20},
		{"Item C", 120, 30},
		{"Item D", 80, 25},
		{"Item E", 50, 15},
	}

	capacity := 50.0

	fmt.Println("Available items:")
	for _, item := range items {
		fmt.Printf("  %s: value=%.0f, weight=%.0f\n", item.name, item.value, item.weight)
	}
	fmt.Printf("Knapsack capacity: %.0f\n\n", capacity)

	// Create problem
	problem := cbc.NewProblem()
	defer problem.Close()

	// Add binary variables (0 or 1) for each item
	vars := make([]*cbc.Variable, len(items))
	for i := range items {
		vars[i] = problem.AddIntegerVariable(items[i].name, 0, 1)
	}

	// Set objective: maximize total value
	objective := make(map[*cbc.Variable]float64)
	for i := range items {
		objective[vars[i]] = items[i].value
	}
	problem.SetObjective(objective, cbc.Maximize)

	// Add weight constraint
	weightConstraint := make(map[*cbc.Variable]float64)
	for i := range items {
		weightConstraint[vars[i]] = items[i].weight
	}
	problem.AddConstraintLe(weightConstraint, capacity)

	// Solve
	solution, err := problem.Solve()
	if err != nil {
		log.Fatal(err)
	}

	// Display results
	fmt.Printf("Solution Status: %s\n", solution.Status)
	fmt.Printf("Total Value: %.2f\n", solution.Objective)
	fmt.Println("\nSelected items:")

	totalWeight := 0.0
	totalValue := 0.0
	for i := range items {
		if solution.Variables[items[i].name] > 0.5 { // Check if selected (binary variable)
			fmt.Printf("  ✓ %s (value=%.0f, weight=%.0f)\n", items[i].name, items[i].value, items[i].weight)
			totalWeight += items[i].weight
			totalValue += items[i].value
		}
	}

	fmt.Printf("\nTotal weight used: %.0f / %.0f\n", totalWeight, capacity)
	fmt.Printf("Total value achieved: %.0f\n", totalValue)
}
