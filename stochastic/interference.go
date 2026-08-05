package stochastic

import (
	"fmt"
	"math"

	"gonum.org/v1/gonum/mat"
)

// InterferenceMatrix is the discrepancy between the direct transition matrix
// and the Chapman-Kolmogorov composition:
//
//	Δᵢⱼ(t, t', t₀) = Γᵢⱼ(t←t₀) − Σₖ Γᵢₖ(t←t') Γₖⱼ(t'←t₀)
//
// Entries may be negative — Δ is not required to be stochastic.
//
// For any Markov chain, Δ = 0 at every triple of times (Chapman-Kolmogorov
// holds everywhere). For an indivisible stochastic process, Δ ≠ 0, and its
// Frobenius norm ‖Δ‖_F quantifies the degree of non-Markovian behaviour.
//
// This quantity is called the "qCor discrepancy" in arXiv:2512.18105.
type InterferenceMatrix struct {
	m *mat.Dense
	n int
}

// Interference computes Δ = later − mid·earlier.
// Returns an error if the three matrices do not share the same dimension.
func Interference(later, mid, earlier TransitionMatrix) (InterferenceMatrix, error) {
	if later.n != mid.n || mid.n != earlier.n {
		return InterferenceMatrix{}, fmt.Errorf(
			"dimension mismatch: later=%d, mid=%d, earlier=%d",
			later.n, mid.n, earlier.n,
		)
	}
	var composed mat.Dense
	composed.Mul(mid.m, earlier.m)
	var delta mat.Dense
	delta.Sub(later.m, &composed)
	return InterferenceMatrix{m: &delta, n: later.n}, nil
}

// At returns Δᵢⱼ.
func (d InterferenceMatrix) At(i, j int) float64 { return d.m.At(i, j) }

// Dims returns N.
func (d InterferenceMatrix) Dims() int { return d.n }

// IsZero reports whether max|Δᵢⱼ| < tol.
// True means the Chapman-Kolmogorov equation holds at this triple of times.
// False means the process is indivisible at this triple.
func (d InterferenceMatrix) IsZero(tol float64) bool {
	return d.MaxAbsEntry() < tol
}

// FrobeniusNorm returns ‖Δ‖_F = √(Σᵢⱼ Δᵢⱼ²).
// Zero for any Markov chain; positive values quantify indivisibility.
func (d InterferenceMatrix) FrobeniusNorm() float64 {
	sum := 0.0
	for i := 0; i < d.n; i++ {
		for j := 0; j < d.n; j++ {
			v := d.m.At(i, j)
			sum += v * v
		}
	}
	return math.Sqrt(sum)
}

// MaxAbsEntry returns max|Δᵢⱼ|.
func (d InterferenceMatrix) MaxAbsEntry() float64 {
	max := 0.0
	for i := 0; i < d.n; i++ {
		for j := 0; j < d.n; j++ {
			if v := math.Abs(d.m.At(i, j)); v > max {
				max = v
			}
		}
	}
	return max
}

// RawDense returns the underlying *mat.Dense.
// Callers must not modify the returned matrix.
func (d InterferenceMatrix) RawDense() *mat.Dense { return d.m }
