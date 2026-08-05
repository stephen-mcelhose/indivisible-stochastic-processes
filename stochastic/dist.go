package stochastic

import (
	"fmt"
	"math"

	"gonum.org/v1/gonum/mat"
)

// ProbDist is a probability distribution over N discrete configurations.
//
// Invariant: pᵢ ≥ 0 for all i, and Σᵢ pᵢ = 1.
type ProbDist struct {
	vec *mat.VecDense
}

// NewProbDist constructs a ProbDist from p.
// Returns an error if any entry is negative or |Σᵢ pᵢ − 1| > 1e-10.
func NewProbDist(p []float64) (ProbDist, error) {
	if len(p) == 0 {
		return ProbDist{}, fmt.Errorf("probability distribution must have at least one element")
	}
	sum := 0.0
	for i, v := range p {
		if v < 0 {
			return ProbDist{}, fmt.Errorf("entry %d is negative: %g", i, v)
		}
		sum += v
	}
	if math.Abs(sum-1.0) > 1e-10 {
		return ProbDist{}, fmt.Errorf("entries sum to %g, want 1 within 1e-10", sum)
	}
	data := make([]float64, len(p))
	copy(data, p)
	return ProbDist{vec: mat.NewVecDense(len(p), data)}, nil
}

// UniformDist returns the uniform distribution over n configurations: pᵢ = 1/n.
func UniformDist(n int) ProbDist {
	if n <= 0 {
		panic(fmt.Sprintf("UniformDist: n must be positive, got %d", n))
	}
	data := make([]float64, n)
	v := 1.0 / float64(n)
	for i := range data {
		data[i] = v
	}
	return ProbDist{vec: mat.NewVecDense(n, data)}
}

// PointMass returns the distribution concentrated on configuration i:
// pᵢ = 1, all others 0.
func PointMass(n, i int) ProbDist {
	if n <= 0 {
		panic(fmt.Sprintf("PointMass: n must be positive, got %d", n))
	}
	if i < 0 || i >= n {
		panic(fmt.Sprintf("PointMass: i=%d out of range [0,%d)", i, n))
	}
	data := make([]float64, n)
	data[i] = 1.0
	return ProbDist{vec: mat.NewVecDense(n, data)}
}

// Len returns the number of configurations N.
func (p ProbDist) Len() int {
	if p.vec == nil {
		return 0
	}
	return p.vec.Len()
}

// At returns pᵢ.
func (p ProbDist) At(i int) float64 {
	return p.vec.AtVec(i)
}

// IsValid reports whether pᵢ ≥ −tol for all i and |Σᵢ pᵢ − 1| ≤ tol.
func (p ProbDist) IsValid(tol float64) bool {
	if p.vec == nil {
		return false
	}
	sum := 0.0
	for i := 0; i < p.Len(); i++ {
		v := p.vec.AtVec(i)
		if v < -tol {
			return false
		}
		sum += v
	}
	return math.Abs(sum-1.0) <= tol
}

// Entropy returns the Shannon entropy H(p) = −Σᵢ pᵢ ln pᵢ, in nats.
// Convention: 0 · ln 0 = 0.
func (p ProbDist) Entropy() float64 {
	h := 0.0
	for i := 0; i < p.Len(); i++ {
		v := p.vec.AtVec(i)
		if v > 0 {
			h -= v * math.Log(v)
		}
	}
	return h
}

// RawVec returns the underlying *mat.VecDense.
// Callers must not modify the returned vector.
func (p ProbDist) RawVec() *mat.VecDense {
	return p.vec
}
