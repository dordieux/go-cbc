package cbc

import (
	"math"
)

// Sense represents optimization direction
type Sense int

const (
	Minimize Sense = iota
	Maximize
)

// Variable represents a decision variable
type Variable struct {
	Name      string
	Lower     float64
	Upper     float64
	IsInteger bool
	index     int
}

// Constraint represents a linear constraint
type Constraint struct {
	Coefficients map[*Variable]float64
	Lower        float64
	Upper        float64
}

// ProblemBuilder provides a high-level API for building optimization problems
type ProblemBuilder struct {
	model       *Model
	variables   []*Variable
	constraints []Constraint
	objective   map[*Variable]float64
	sense       Sense
}

// Solution represents the solution to an optimization problem
type Solution struct {
	Status    SolveStatus
	Objective float64
	Variables map[string]float64
}

// NewProblem creates a new problem builder
func NewProblem() *ProblemBuilder {
	return &ProblemBuilder{
		model:       NewModel(),
		variables:   []*Variable{},
		constraints: []Constraint{},
		objective:   make(map[*Variable]float64),
		sense:       Minimize,
	}
}

// Close frees the resources
func (p *ProblemBuilder) Close() {
	if p.model != nil {
		p.model.Close()
	}
}

// AddVariable adds a new decision variable
func (p *ProblemBuilder) AddVariable(name string, lower, upper float64, isInteger bool) *Variable {
	v := &Variable{
		Name:      name,
		Lower:     lower,
		Upper:     upper,
		IsInteger: isInteger,
		index:     len(p.variables),
	}
	p.variables = append(p.variables, v)
	return v
}

// AddIntegerVariable adds a new integer decision variable
func (p *ProblemBuilder) AddIntegerVariable(name string, lower, upper float64) *Variable {
	return p.AddVariable(name, lower, upper, true)
}

// AddContinuousVariable adds a new continuous decision variable
func (p *ProblemBuilder) AddContinuousVariable(name string, lower, upper float64) *Variable {
	return p.AddVariable(name, lower, upper, false)
}

// SetObjective sets the objective function
func (p *ProblemBuilder) SetObjective(coefficients map[*Variable]float64, sense Sense) {
	p.objective = coefficients
	p.sense = sense
}

// AddConstraint adds a constraint with lower and upper bounds
func (p *ProblemBuilder) AddConstraint(coefficients map[*Variable]float64, lower, upper float64) {
	p.constraints = append(p.constraints, Constraint{
		Coefficients: coefficients,
		Lower:        lower,
		Upper:        upper,
	})
}

// AddConstraintEq adds an equality constraint (lower == upper)
func (p *ProblemBuilder) AddConstraintEq(coefficients map[*Variable]float64, rhs float64) {
	p.AddConstraint(coefficients, rhs, rhs)
}

// AddConstraintLe adds a less-than-or-equal constraint
func (p *ProblemBuilder) AddConstraintLe(coefficients map[*Variable]float64, rhs float64) {
	p.AddConstraint(coefficients, -math.Inf(1), rhs)
}

// AddConstraintGe adds a greater-than-or-equal constraint
func (p *ProblemBuilder) AddConstraintGe(coefficients map[*Variable]float64, rhs float64) {
	p.AddConstraint(coefficients, rhs, math.Inf(1))
}

// Solve solves the optimization problem
func (p *ProblemBuilder) Solve() (*Solution, error) {
	// Build the problem matrix in column-major format
	numCols := len(p.variables)
	numRows := len(p.constraints)

	// Column bounds and objective
	colLower := make([]float64, numCols)
	colUpper := make([]float64, numCols)
	objective := make([]float64, numCols)

	for i, v := range p.variables {
		colLower[i] = v.Lower
		colUpper[i] = v.Upper
		if coef, ok := p.objective[v]; ok {
			objective[i] = coef
		}
	}

	// Row bounds
	rowLower := make([]float64, numRows)
	rowUpper := make([]float64, numRows)

	for i, c := range p.constraints {
		rowLower[i] = c.Lower
		rowUpper[i] = c.Upper
	}

	// Build sparse matrix in column-major format
	starts := make([]int, numCols+1)
	indices := []int{}
	values := []float64{}

	for colIdx, v := range p.variables {
		starts[colIdx] = len(indices)

		// Go through each constraint to find coefficients for this variable
		for rowIdx, c := range p.constraints {
			if coef, ok := c.Coefficients[v]; ok && coef != 0 {
				indices = append(indices, rowIdx)
				values = append(values, coef)
			}
		}
	}
	starts[numCols] = len(indices)

	// Load the problem
	p.model.LoadProblem(
		numCols, numRows,
		starts, indices, values,
		colLower, colUpper, objective,
		rowLower, rowUpper,
	)

	// Set integer variables
	for i, v := range p.variables {
		if v.IsInteger {
			p.model.SetInteger(i)
		}
	}

	// Set optimization direction
	if p.sense == Maximize {
		p.model.SetOptimizationDirection(-1.0)
	} else {
		p.model.SetOptimizationDirection(1.0)
	}

	// Solve
	if err := p.model.Solve(); err != nil {
		// Even if solve fails, we can still get status
		status := p.model.GetStatus()
		return &Solution{
			Status:    status,
			Objective: 0,
			Variables: make(map[string]float64),
		}, err
	}

	// Get solution
	status := p.model.GetStatus()
	objectiveValue := p.model.GetObjectiveValue()
	colSolution := p.model.GetColSolution()

	solution := &Solution{
		Status:    status,
		Objective: objectiveValue,
		Variables: make(map[string]float64),
	}

	for i, v := range p.variables {
		if i < len(colSolution) {
			solution.Variables[v.Name] = colSolution[i]
		}
	}

	return solution, nil
}

// String returns a string representation of the solution status
func (s SolveStatus) String() string {
	switch s {
	case Optimal:
		return "Optimal"
	case Infeasible:
		return "Infeasible"
	case Unbounded:
		return "Unbounded"
	case Abandoned:
		return "Abandoned"
	case Error:
		return "Error"
	default:
		return "Unknown"
	}
}
