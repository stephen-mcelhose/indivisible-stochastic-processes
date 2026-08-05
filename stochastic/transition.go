package stochastic

import (
	"fmt"
	"math"

	"gonum.org/v1/gonum/mat"
)

// TransitionMatrix is an N×N column-stochastic matrix representing a
// (possibly indivisible) stochastic process.
//
// Convention: Γᵢⱼ(t←t₀) = P(configuration i at t | configuration j at t₀).
// Each column sums to one: Σᵢ Γᵢⱼ = 1 for all j.
//
// Marginalisation: p(t) = Γ · p(t₀)
// Composition:     Γ(t←t₀) = Γ(t←t') · Γ(t'←t₀)
type TransitionMatrix struct {
	m *mat.Dense
	n int
}

// NewTransitionMatrix constructs a TransitionMatrix from a row-major slice of
// slices where data[i][j] = Γᵢⱼ.
// Returns an error if the data is not square, contains negative entries, or any
// column does not sum to 1 within 1e-10.
func NewTransitionMatrix(data [][]float64) (TransitionMatrix, error) {
	if len(data) == 0 {
		return TransitionMatrix{}, fmt.Errorf("data must have at least one row")
	}
	n := len(data)
	flat := make([]float64, n*n)
	for i, row := range data {
		if len(row) != n {
			return TransitionMatrix{}, fmt.Errorf("row %d has length %d, want %d", i, len(row), n)
		}
		copy(flat[i*n:], row)
	}
	g := TransitionMatrix{m: mat.NewDense(n, n, flat), n: n}
	if err := g.checkValid(1e-10); err != nil {
		return TransitionMatrix{}, err
	}
	return g, nil
}

// FromDense wraps a *mat.Dense as a TransitionMatrix after cloning and validating it.
func FromDense(m *mat.Dense) (TransitionMatrix, error) {
	if m == nil {
		return TransitionMatrix{}, fmt.Errorf("nil matrix")
	}
	r, c := m.Dims()
	if r != c {
		return TransitionMatrix{}, fmt.Errorf("matrix must be square, got %d×%d", r, c)
	}
	clone := mat.DenseCopyOf(m)
	g := TransitionMatrix{m: clone, n: r}
	if err := g.checkValid(1e-10); err != nil {
		return TransitionMatrix{}, err
	}
	return g, nil
}

// IdentityTransition returns the N×N identity matrix as a TransitionMatrix.
// Evolve under the identity leaves any ProbDist unchanged: Γ·p = p.
func IdentityTransition(n int) TransitionMatrix {
	if n <= 0 {
		panic(fmt.Sprintf("IdentityTransition: n must be positive, got %d", n))
	}
	m := mat.NewDense(n, n, nil)
	for i := 0; i < n; i++ {
		m.Set(i, i, 1.0)
	}
	return TransitionMatrix{m: m, n: n}
}

// UniformTransition returns the N×N matrix with all entries 1/N.
// Evolve under this kernel maps any distribution to the uniform distribution.
func UniformTransition(n int) TransitionMatrix {
	if n <= 0 {
		panic(fmt.Sprintf("UniformTransition: n must be positive, got %d", n))
	}
	v := 1.0 / float64(n)
	data := make([]float64, n*n)
	for i := range data {
		data[i] = v
	}
	return TransitionMatrix{m: mat.NewDense(n, n, data), n: n}
}

// Dims returns N, the number of configurations.
func (g TransitionMatrix) Dims() int { return g.n }

// At returns Γᵢⱼ.
func (g TransitionMatrix) At(i, j int) float64 { return g.m.At(i, j) }

// checkValid is the internal validator.
func (g TransitionMatrix) checkValid(tol float64) error {
	for j := 0; j < g.n; j++ {
		sum := 0.0
		for i := 0; i < g.n; i++ {
			v := g.m.At(i, j)
			if v < -tol {
				return fmt.Errorf("negative entry at (%d,%d): %g", i, j, v)
			}
			sum += v
		}
		if math.Abs(sum-1.0) > tol {
			return fmt.Errorf("column %d sums to %g, want 1 within %g", j, sum, tol)
		}
	}
	return nil
}

// IsValid reports whether Γ is column-stochastic within tol.
func (g TransitionMatrix) IsValid(tol float64) bool {
	return g.checkValid(tol) == nil
}

// IsDoublyStochastic reports whether both row sums and column sums equal 1
// within tol. Double stochasticity is a necessary condition for a transition
// matrix to be unistochastic (see the unistochastic layer).
func (g TransitionMatrix) IsDoublyStochastic(tol float64) bool {
	for i := 0; i < g.n; i++ {
		rowSum := 0.0
		colSum := 0.0
		for k := 0; k < g.n; k++ {
			rowSum += g.m.At(i, k)
			colSum += g.m.At(k, i)
		}
		if math.Abs(rowSum-1.0) > tol || math.Abs(colSum-1.0) > tol {
			return false
		}
	}
	return true
}

// Evolve returns the evolved distribution p(t) = Γ · p(t₀).
func (g TransitionMatrix) Evolve(p ProbDist) (ProbDist, error) {
	if p.Len() != g.n {
		return ProbDist{}, fmt.Errorf(
			"dimension mismatch: Γ is %d×%d, p has length %d", g.n, g.n, p.Len(),
		)
	}
	out := mat.NewVecDense(g.n, nil)
	out.MulVec(g.m, p.vec)
	return ProbDist{vec: out}, nil
}

// Compose returns Γ(t←t₀) = g · earlier, the composition of g (acting later)
// with earlier (acting earlier). Both matrices must share the same dimension.
func (g TransitionMatrix) Compose(earlier TransitionMatrix) (TransitionMatrix, error) {
	if g.n != earlier.n {
		return TransitionMatrix{}, fmt.Errorf(
			"dimension mismatch: %d×%d · %d×%d", g.n, g.n, earlier.n, earlier.n,
		)
	}
	var out mat.Dense
	out.Mul(g.m, earlier.m)
	return TransitionMatrix{m: &out, n: g.n}, nil
}

// Stationary finds p such that Γ·p = p by power iteration on a uniform start.
// Requires the chain to be ergodic; reducible chains may not converge.
// Returns an error if convergence is not reached within maxIter steps.
func (g TransitionMatrix) Stationary(tol float64, maxIter int) (ProbDist, error) {
	if maxIter <= 0 {
		maxIter = 1000
	}
	p := UniformDist(g.n)
	for iter := 0; iter < maxIter; iter++ {
		next, err := g.Evolve(p)
		if err != nil {
			return ProbDist{}, err
		}
		delta := 0.0
		for i := 0; i < g.n; i++ {
			if d := math.Abs(next.At(i) - p.At(i)); d > delta {
				delta = d
			}
		}
		p = next
		if delta <= tol {
			return p, nil
		}
	}
	return ProbDist{}, fmt.Errorf(
		"stationary iteration did not converge within %d steps", maxIter,
	)
}

// Trace returns the induced column-stochastic kernel on a subset of states.
//
// Given the partition of {0,…,N-1} into A (subset) and Aᶜ (complement),
// the induced kernel is the Schur complement:
//
//	Γ_A = a + b · (I − c)⁻¹ · d
//
// where the blocks of Γ (rows then columns, A-indices first) are:
//
//	a = Γ[A, A],    b = Γ[A, Aᶜ],
//	d = Γ[Aᶜ, A],  c = Γ[Aᶜ, Aᶜ].
//
// This sums the probability of going from any state in A to any state in A,
// over all paths that may visit Aᶜ any number of times in between.
//
// In the ISP narrative, Trace is the operation that goes in the direction
// opposite to the Markovian embedding: it reduces a larger Markovian system
// to the induced (generically non-Markovian) dynamics on a subset, analogous
// to the quantum partial trace.
//
// Returns an error if subset is empty, contains out-of-range or duplicate
// indices, or if (I−c) is singular (Aᶜ states are absorbing).
func (g TransitionMatrix) Trace(subset []int, tol float64) (TransitionMatrix, error) {
	if len(subset) == 0 {
		return TransitionMatrix{}, fmt.Errorf("subset must be non-empty")
	}
	A := sortedUnique(subset)
	for _, idx := range A {
		if idx < 0 || idx >= g.n {
			return TransitionMatrix{}, fmt.Errorf(
				"subset index %d out of range [0,%d)", idx, g.n,
			)
		}
	}
	if len(A) == g.n {
		// Subset is the full state space — return a clone.
		clone := mat.DenseCopyOf(g.m)
		return TransitionMatrix{m: clone, n: g.n}, nil
	}

	Ac := complementIndices(g.n, A)
	a := submatrix(g.m, A, A)
	b := submatrix(g.m, A, Ac)
	c := submatrix(g.m, Ac, Ac)
	d := submatrix(g.m, Ac, A)

	// Build (I − c).
	m := len(Ac)
	IminusC := mat.NewDense(m, m, nil)
	for i := 0; i < m; i++ {
		for j := 0; j < m; j++ {
			v := -c.At(i, j)
			if i == j {
				v += 1.0
			}
			IminusC.Set(i, j, v)
		}
	}

	// Solve (I − c) · X = d  →  X = (I − c)⁻¹ · d.
	var X mat.Dense
	if err := X.Solve(IminusC, d); err != nil {
		return TransitionMatrix{}, fmt.Errorf(
			"Trace: (I−c) is singular — Aᶜ states may be absorbing: %w", err,
		)
	}

	// Γ_A = a + b · X.
	var bX mat.Dense
	bX.Mul(b, &X)
	var result mat.Dense
	result.Add(a, &bX)

	// Renormalise columns to correct for floating-point drift.
	k := len(A)
	for j := 0; j < k; j++ {
		sum := 0.0
		for i := 0; i < k; i++ {
			v := result.At(i, j)
			if v < 0 {
				// Clamp small negatives that arise from floating-point cancellation.
				if v < -tol {
					return TransitionMatrix{}, fmt.Errorf(
						"Trace: negative entry (%d,%d)=%g exceeds tol %g", i, j, v, tol,
					)
				}
				result.Set(i, j, 0)
			}
			sum += result.At(i, j)
		}
		if math.Abs(sum) < tol {
			return TransitionMatrix{}, fmt.Errorf(
				"Trace: column %d has near-zero sum %g — subset may be unreachable", j, sum,
			)
		}
		for i := 0; i < k; i++ {
			result.Set(i, j, result.At(i, j)/sum)
		}
	}

	return TransitionMatrix{m: &result, n: k}, nil
}

// RawDense returns the underlying *mat.Dense.
// Callers must not modify the returned matrix.
func (g TransitionMatrix) RawDense() *mat.Dense { return g.m }

// ChapmanKolmogorov reports whether later ≈ mid·earlier within tol
// (max-element norm).
//
// Returns true  if the Chapman-Kolmogorov equation holds at this triple of
// times — the process is Markov-consistent here.
// Returns false if it fails — a signature of indivisibility.
//
// See also Interference, which returns the full discrepancy matrix Δ.
func ChapmanKolmogorov(later, mid, earlier TransitionMatrix, tol float64) (bool, error) {
	delta, err := Interference(later, mid, earlier)
	if err != nil {
		return false, err
	}
	return delta.MaxAbsEntry() <= tol, nil
}
