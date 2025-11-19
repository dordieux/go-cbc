package cbc

// #cgo CFLAGS: -I/opt/homebrew/include/cbc/coin -I/opt/homebrew/include/coinutils/coin -I/opt/homebrew/include/osi/coin -I/opt/homebrew/include/clp/coin -I/opt/homebrew/include/cgl/coin
// #cgo LDFLAGS: -L/opt/homebrew/lib -lCbc -lCbcSolver -lCgl -lOsiClp -lClp -lOsi -lCoinUtils -lm
// #include <Cbc_C_Interface.h>
// #include <stdlib.h>
import "C"
import (
	"fmt"
	"unsafe"
)

// Model represents a CBC optimization model
type Model struct {
	ptr unsafe.Pointer // Using unsafe.Pointer instead of *C.Cbc_Model
}

// SolveStatus represents the status after solving
type SolveStatus int

const (
	Optimal SolveStatus = iota
	Infeasible
	Unbounded
	Abandoned
	Error
)

// NewModel creates a new CBC model
func NewModel() *Model {
	return &Model{
		ptr: C.Cbc_newModel(),
	}
}

// Close frees the model resources
func (m *Model) Close() {
	if m.ptr != nil {
		C.Cbc_deleteModel(m.ptr)
		m.ptr = nil
	}
}

// LoadProblem loads a problem into the model
func (m *Model) LoadProblem(numCols int, numRows int,
	starts []int, indices []int, values []float64,
	colLower []float64, colUpper []float64, objective []float64,
	rowLower []float64, rowUpper []float64) {

	var startsPtr *C.CoinBigIndex
	var indicesPtr *C.int
	var valuesPtr *C.double
	var colLowerPtr *C.double
	var colUpperPtr *C.double
	var objectivePtr *C.double
	var rowLowerPtr *C.double
	var rowUpperPtr *C.double

	if len(starts) > 0 {
		cStarts := make([]C.CoinBigIndex, len(starts))
		for i, v := range starts {
			cStarts[i] = C.CoinBigIndex(v)
		}
		startsPtr = &cStarts[0]
	}

	if len(indices) > 0 {
		cIndices := make([]C.int, len(indices))
		for i, v := range indices {
			cIndices[i] = C.int(v)
		}
		indicesPtr = &cIndices[0]
	}

	if len(values) > 0 {
		cValues := make([]C.double, len(values))
		for i, v := range values {
			cValues[i] = C.double(v)
		}
		valuesPtr = &cValues[0]
	}

	if len(colLower) > 0 {
		cColLower := make([]C.double, len(colLower))
		for i, v := range colLower {
			cColLower[i] = C.double(v)
		}
		colLowerPtr = &cColLower[0]
	}

	if len(colUpper) > 0 {
		cColUpper := make([]C.double, len(colUpper))
		for i, v := range colUpper {
			cColUpper[i] = C.double(v)
		}
		colUpperPtr = &cColUpper[0]
	}

	if len(objective) > 0 {
		cObjective := make([]C.double, len(objective))
		for i, v := range objective {
			cObjective[i] = C.double(v)
		}
		objectivePtr = &cObjective[0]
	}

	if len(rowLower) > 0 {
		cRowLower := make([]C.double, len(rowLower))
		for i, v := range rowLower {
			cRowLower[i] = C.double(v)
		}
		rowLowerPtr = &cRowLower[0]
	}

	if len(rowUpper) > 0 {
		cRowUpper := make([]C.double, len(rowUpper))
		for i, v := range rowUpper {
			cRowUpper[i] = C.double(v)
		}
		rowUpperPtr = &cRowUpper[0]
	}

	C.Cbc_loadProblem(
		m.ptr,
		C.int(numCols),
		C.int(numRows),
		startsPtr,
		indicesPtr,
		valuesPtr,
		colLowerPtr,
		colUpperPtr,
		objectivePtr,
		rowLowerPtr,
		rowUpperPtr,
	)
}

// SetInteger marks a column as integer
func (m *Model) SetInteger(index int) {
	C.Cbc_setInteger(m.ptr, C.int(index))
}

// SetOptimizationDirection sets maximization (-1) or minimization (1)
func (m *Model) SetOptimizationDirection(direction float64) {
	C.Cbc_setObjSense(m.ptr, C.double(direction))
}

// Solve solves the model
func (m *Model) Solve() error {
	result := C.Cbc_solve(m.ptr)
	if result != 0 {
		return fmt.Errorf("solve failed with code %d", result)
	}
	return nil
}

// GetStatus returns the solution status
func (m *Model) GetStatus() SolveStatus {
	if C.Cbc_isProvenOptimal(m.ptr) == 1 {
		return Optimal
	}
	if C.Cbc_isProvenInfeasible(m.ptr) == 1 {
		return Infeasible
	}
	if C.Cbc_isContinuousUnbounded(m.ptr) == 1 {
		return Unbounded
	}
	if C.Cbc_isAbandoned(m.ptr) == 1 {
		return Abandoned
	}
	return Error
}

// GetObjectiveValue returns the objective value
func (m *Model) GetObjectiveValue() float64 {
	return float64(C.Cbc_getObjValue(m.ptr))
}

// GetColSolution returns the solution values for variables
func (m *Model) GetColSolution() []float64 {
	numCols := int(C.Cbc_getNumCols(m.ptr))
	if numCols == 0 {
		return []float64{}
	}

	solutionPtr := C.Cbc_getColSolution(m.ptr)
	if solutionPtr == nil {
		return make([]float64, numCols)
	}

	// Convert C array to Go slice
	solution := make([]float64, numCols)
	cArray := (*[1 << 30]C.double)(unsafe.Pointer(solutionPtr))[:numCols:numCols]

	for i := 0; i < numCols; i++ {
		solution[i] = float64(cArray[i])
	}

	return solution
}

// GetNumCols returns the number of columns
func (m *Model) GetNumCols() int {
	return int(C.Cbc_getNumCols(m.ptr))
}

// GetNumRows returns the number of rows
func (m *Model) GetNumRows() int {
	return int(C.Cbc_getNumRows(m.ptr))
}
