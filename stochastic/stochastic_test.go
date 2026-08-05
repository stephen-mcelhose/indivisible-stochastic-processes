package stochastic_test

import (
	"math"
	"testing"

	"github.com/stephen-mcelhose/indivisible-stochastic-processes/stochastic"
)

const tol = 1e-9

// nearlyEqual checks |a - b| <= tol.
func nearlyEqual(a, b, tol float64) bool { return math.Abs(a-b) <= tol }

// checkColStochastic verifies that every column of g sums to 1 within tol.
func checkColStochastic(t *testing.T, g stochastic.TransitionMatrix) {
	t.Helper()
	n := g.Dims()
	for j := 0; j < n; j++ {
		sum := 0.0
		for i := 0; i < n; i++ {
			sum += g.At(i, j)
		}
		if !nearlyEqual(sum, 1.0, tol) {
			t.Errorf("column %d sums to %g, want 1", j, sum)
		}
	}
}

// ── ProbDist ─────────────────────────────────────────────────────────────────

func TestNewProbDist_valid(t *testing.T) {
	p, err := stochastic.NewProbDist([]float64{0.25, 0.75})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.Len() != 2 {
		t.Errorf("Len = %d, want 2", p.Len())
	}
	if !nearlyEqual(p.At(0), 0.25, tol) {
		t.Errorf("p[0] = %g, want 0.25", p.At(0))
	}
}

func TestNewProbDist_rejectsNegative(t *testing.T) {
	_, err := stochastic.NewProbDist([]float64{-0.1, 1.1})
	if err == nil {
		t.Fatal("expected error for negative entry, got nil")
	}
}

func TestNewProbDist_rejectsUnnormalised(t *testing.T) {
	_, err := stochastic.NewProbDist([]float64{0.3, 0.3})
	if err == nil {
		t.Fatal("expected error for sum ≠ 1, got nil")
	}
}

func TestNewProbDist_rejectsEmpty(t *testing.T) {
	_, err := stochastic.NewProbDist([]float64{})
	if err == nil {
		t.Fatal("expected error for empty slice, got nil")
	}
}

func TestUniformDist(t *testing.T) {
	p := stochastic.UniformDist(4)
	if p.Len() != 4 {
		t.Fatalf("Len = %d, want 4", p.Len())
	}
	for i := 0; i < 4; i++ {
		if !nearlyEqual(p.At(i), 0.25, tol) {
			t.Errorf("p[%d] = %g, want 0.25", i, p.At(i))
		}
	}
}

func TestPointMass(t *testing.T) {
	p := stochastic.PointMass(3, 2)
	if p.Len() != 3 {
		t.Fatalf("Len = %d, want 3", p.Len())
	}
	for i := 0; i < 3; i++ {
		want := 0.0
		if i == 2 {
			want = 1.0
		}
		if !nearlyEqual(p.At(i), want, tol) {
			t.Errorf("p[%d] = %g, want %g", i, p.At(i), want)
		}
	}
}

// H(uniform over n) = ln n.
func TestProbDist_Entropy_uniform(t *testing.T) {
	for _, n := range []int{2, 3, 4, 8} {
		p := stochastic.UniformDist(n)
		got := p.Entropy()
		want := math.Log(float64(n))
		if !nearlyEqual(got, want, tol) {
			t.Errorf("n=%d: H=%g, want ln(%d)=%g", n, got, n, want)
		}
	}
}

// H(point mass) = 0.
func TestProbDist_Entropy_pointMass(t *testing.T) {
	p := stochastic.PointMass(5, 3)
	if got := p.Entropy(); got != 0 {
		t.Errorf("H(point mass) = %g, want 0", got)
	}
}

// ── TransitionMatrix ──────────────────────────────────────────────────────────

func TestNewTransitionMatrix_valid(t *testing.T) {
	_, err := stochastic.NewTransitionMatrix([][]float64{
		{0.7, 0.3},
		{0.3, 0.7},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestNewTransitionMatrix_rejectsNegative(t *testing.T) {
	_, err := stochastic.NewTransitionMatrix([][]float64{
		{1.1, -0.1},
		{-0.1, 1.1},
	})
	if err == nil {
		t.Fatal("expected error for negative entry, got nil")
	}
}

func TestNewTransitionMatrix_rejectsNonStochastic(t *testing.T) {
	_, err := stochastic.NewTransitionMatrix([][]float64{
		{0.5, 0.3},
		{0.3, 0.3},
	})
	if err == nil {
		t.Fatal("expected error for column not summing to 1, got nil")
	}
}

func TestNewTransitionMatrix_rejectsNonSquare(t *testing.T) {
	_, err := stochastic.NewTransitionMatrix([][]float64{
		{0.5, 0.5, 0.0},
		{0.5, 0.5, 0.0},
	})
	if err == nil {
		t.Fatal("expected error for non-square data, got nil")
	}
}

func TestIdentityTransition_isValid(t *testing.T) {
	for _, n := range []int{1, 2, 5} {
		g := stochastic.IdentityTransition(n)
		if !g.IsValid(tol) {
			t.Errorf("IdentityTransition(%d) is not column-stochastic", n)
		}
		// Diagonal entries should be 1, off-diagonal 0.
		for i := 0; i < n; i++ {
			for j := 0; j < n; j++ {
				want := 0.0
				if i == j {
					want = 1.0
				}
				if !nearlyEqual(g.At(i, j), want, tol) {
					t.Errorf("Identity[%d,%d] = %g, want %g", i, j, g.At(i, j), want)
				}
			}
		}
	}
}

func TestUniformTransition_isValid(t *testing.T) {
	for _, n := range []int{2, 4} {
		g := stochastic.UniformTransition(n)
		if !g.IsValid(tol) {
			t.Errorf("UniformTransition(%d) is not column-stochastic", n)
		}
		checkColStochastic(t, g)
	}
}

func TestIsDoublyStochastic(t *testing.T) {
	// The symmetric Markov chain Γ = [[0.7,0.3],[0.3,0.7]] is doubly stochastic.
	sym, _ := stochastic.NewTransitionMatrix([][]float64{
		{0.7, 0.3},
		{0.3, 0.7},
	})
	if !sym.IsDoublyStochastic(tol) {
		t.Error("symmetric 2-state chain should be doubly stochastic")
	}

	// A non-symmetric matrix is not doubly stochastic.
	asym, _ := stochastic.NewTransitionMatrix([][]float64{
		{0.8, 0.2},
		{0.2, 0.8},
	})
	// row sums: [1.0, 1.0] — actually this is symmetric too. Use a different one.
	_ = asym
	nonsym, _ := stochastic.NewTransitionMatrix([][]float64{
		{0.9, 0.1},
		{0.1, 0.9},
	})
	// This is also symmetric. Let's use a genuinely non-doubly-stochastic one.
	_ = nonsym

	notDS, _ := stochastic.NewTransitionMatrix([][]float64{
		{0.6, 0.4},
		{0.4, 0.6},
	})
	// row 0 sum = 1.0, row 1 sum = 1.0 — this is doubly stochastic too.
	// Use an asymmetric one:
	_ = notDS
	asym2, _ := stochastic.NewTransitionMatrix([][]float64{
		{0.8, 0.3},
		{0.2, 0.7},
	})
	// col 0: 0.8+0.2=1 ✓, col 1: 0.3+0.7=1 ✓; row 0: 0.8+0.3=1.1 ✗
	if asym2.IsDoublyStochastic(tol) {
		t.Error("asymmetric matrix should not be doubly stochastic")
	}
}

// ── Evolve ───────────────────────────────────────────────────────────────────

// Γ · uniform = uniform, for any column-stochastic Γ. Actually this only
// holds for doubly stochastic Γ.  Use identity instead.
// Γ_identity · p = p for any p.
func TestEvolve_identityIsIdentity(t *testing.T) {
	g := stochastic.IdentityTransition(3)
	p := stochastic.UniformDist(3)
	q, err := g.Evolve(p)
	if err != nil {
		t.Fatalf("Evolve error: %v", err)
	}
	for i := 0; i < 3; i++ {
		if !nearlyEqual(q.At(i), p.At(i), tol) {
			t.Errorf("q[%d] = %g, want %g", i, q.At(i), p.At(i))
		}
	}
}

// Γ_uniform · p = uniform, for any p.
func TestEvolve_uniformErasesMemory(t *testing.T) {
	g := stochastic.UniformTransition(4)
	p := stochastic.PointMass(4, 2)
	q, err := g.Evolve(p)
	if err != nil {
		t.Fatalf("Evolve error: %v", err)
	}
	for i := 0; i < 4; i++ {
		if !nearlyEqual(q.At(i), 0.25, tol) {
			t.Errorf("q[%d] = %g, want 0.25", i, q.At(i))
		}
	}
}

func TestEvolve_dimensionMismatch(t *testing.T) {
	g := stochastic.IdentityTransition(3)
	p := stochastic.UniformDist(4)
	_, err := g.Evolve(p)
	if err == nil {
		t.Fatal("expected dimension mismatch error, got nil")
	}
}

// ── Compose ───────────────────────────────────────────────────────────────────

// Γ · I = Γ  and  I · Γ = Γ.
func TestCompose_withIdentity(t *testing.T) {
	g, _ := stochastic.NewTransitionMatrix([][]float64{
		{0.6, 0.2},
		{0.4, 0.8},
	})
	id := stochastic.IdentityTransition(2)

	right, err := g.Compose(id)
	if err != nil {
		t.Fatalf("g·I error: %v", err)
	}
	left, err := id.Compose(g)
	if err != nil {
		t.Fatalf("I·g error: %v", err)
	}

	for i := 0; i < 2; i++ {
		for j := 0; j < 2; j++ {
			if !nearlyEqual(right.At(i, j), g.At(i, j), tol) {
				t.Errorf("(g·I)[%d,%d] = %g, want %g", i, j, right.At(i, j), g.At(i, j))
			}
			if !nearlyEqual(left.At(i, j), g.At(i, j), tol) {
				t.Errorf("(I·g)[%d,%d] = %g, want %g", i, j, left.At(i, j), g.At(i, j))
			}
		}
	}
}

// ── Stationary ────────────────────────────────────────────────────────────────

// For Γ = [[0.7, 0.4], [0.3, 0.6]], π₀ = 4/7, π₁ = 3/7.
//
// Derivation: Γ·π = π gives 0.7π₀ + 0.4π₁ = π₀ → 0.4π₁ = 0.3π₀ → π₀/π₁ = 4/3.
// Combined with π₀ + π₁ = 1: π₀ = 4/7, π₁ = 3/7.
func TestStationary_twoState(t *testing.T) {
	g, _ := stochastic.NewTransitionMatrix([][]float64{
		{0.7, 0.4},
		{0.3, 0.6},
	})
	pi, err := g.Stationary(1e-12, 5000)
	if err != nil {
		t.Fatalf("Stationary error: %v", err)
	}
	if !nearlyEqual(pi.At(0), 4.0/7.0, 1e-9) {
		t.Errorf("π₀ = %g, want 4/7 ≈ %g", pi.At(0), 4.0/7.0)
	}
	if !nearlyEqual(pi.At(1), 3.0/7.0, 1e-9) {
		t.Errorf("π₁ = %g, want 3/7 ≈ %g", pi.At(1), 3.0/7.0)
	}
}

// Stationary is a fixed point: Γ·π = π.
func TestStationary_isFixedPoint(t *testing.T) {
	g, _ := stochastic.NewTransitionMatrix([][]float64{
		{0.7, 0.4},
		{0.3, 0.6},
	})
	pi, err := g.Stationary(1e-12, 5000)
	if err != nil {
		t.Fatalf("Stationary error: %v", err)
	}
	gpi, err := g.Evolve(pi)
	if err != nil {
		t.Fatalf("Evolve error: %v", err)
	}
	for i := 0; i < 2; i++ {
		if !nearlyEqual(gpi.At(i), pi.At(i), 1e-9) {
			t.Errorf("(Γ·π)[%d] = %g, want π[%d] = %g", i, gpi.At(i), i, pi.At(i))
		}
	}
}

// ── Trace ─────────────────────────────────────────────────────────────────────
//
// Test with a 4-state column-stochastic matrix and subset A = {0, 1}.
//
// The 4-state kernel is:
//
//	Γ = [[3/5,  3/10, 2/5,  1/5 ],
//	     [1/5,  1/2,  3/10, 2/5 ],
//	     [1/5,  1/10, 1/5,  0   ],
//	     [0,    1/10, 1/10, 2/5 ]]
//
// The Schur complement formula Γ_A = a + b·(I−c)⁻¹·d gives (verified by hand):
//
//	Γ_A = [[17/24, 31/80],
//	        [7/24,  49/80]]
func TestTrace_fourStateToTwo(t *testing.T) {
	g, err := stochastic.NewTransitionMatrix([][]float64{
		{0.6, 0.3, 0.4, 0.2},
		{0.2, 0.5, 0.3, 0.4},
		{0.2, 0.1, 0.2, 0.0},
		{0.0, 0.1, 0.1, 0.4},
	})
	if err != nil {
		t.Fatalf("NewTransitionMatrix: %v", err)
	}

	got, err := g.Trace([]int{0, 1}, 1e-9)
	if err != nil {
		t.Fatalf("Trace error: %v", err)
	}

	// Expected: Γ_A[0,0]=17/24, Γ_A[0,1]=31/80, Γ_A[1,0]=7/24, Γ_A[1,1]=49/80.
	want := [2][2]float64{
		{17.0 / 24.0, 31.0 / 80.0},
		{7.0 / 24.0, 49.0 / 80.0},
	}
	for i := 0; i < 2; i++ {
		for j := 0; j < 2; j++ {
			if !nearlyEqual(got.At(i, j), want[i][j], 1e-9) {
				t.Errorf("Γ_A[%d,%d] = %g, want %g", i, j, got.At(i, j), want[i][j])
			}
		}
	}
	checkColStochastic(t, got)
}

// Tracing to the full state space returns a copy of the original matrix.
func TestTrace_fullSubset(t *testing.T) {
	g, _ := stochastic.NewTransitionMatrix([][]float64{
		{0.6, 0.2},
		{0.4, 0.8},
	})
	tr, err := g.Trace([]int{0, 1}, 1e-9)
	if err != nil {
		t.Fatalf("Trace error: %v", err)
	}
	for i := 0; i < 2; i++ {
		for j := 0; j < 2; j++ {
			if !nearlyEqual(tr.At(i, j), g.At(i, j), tol) {
				t.Errorf("[%d,%d]: got %g, want %g", i, j, tr.At(i, j), g.At(i, j))
			}
		}
	}
}

// Duplicate indices in the subset should be handled gracefully (deduplicated).
func TestTrace_duplicateIndices(t *testing.T) {
	g, _ := stochastic.NewTransitionMatrix([][]float64{
		{0.6, 0.3, 0.4, 0.2},
		{0.2, 0.5, 0.3, 0.4},
		{0.2, 0.1, 0.2, 0.0},
		{0.0, 0.1, 0.1, 0.4},
	})
	// {0, 0, 1} should behave the same as {0, 1}.
	got1, err := g.Trace([]int{0, 1}, 1e-9)
	if err != nil {
		t.Fatalf("Trace {0,1} error: %v", err)
	}
	got2, err := g.Trace([]int{0, 0, 1}, 1e-9)
	if err != nil {
		t.Fatalf("Trace {0,0,1} error: %v", err)
	}
	for i := 0; i < 2; i++ {
		for j := 0; j < 2; j++ {
			if !nearlyEqual(got1.At(i, j), got2.At(i, j), tol) {
				t.Errorf("mismatch at [%d,%d]: %g vs %g", i, j, got1.At(i, j), got2.At(i, j))
			}
		}
	}
}

func TestTrace_rejectsEmpty(t *testing.T) {
	g := stochastic.IdentityTransition(3)
	_, err := g.Trace([]int{}, tol)
	if err == nil {
		t.Fatal("expected error for empty subset, got nil")
	}
}

func TestTrace_rejectsOutOfRange(t *testing.T) {
	g := stochastic.IdentityTransition(3)
	_, err := g.Trace([]int{0, 5}, tol)
	if err == nil {
		t.Fatal("expected error for out-of-range index, got nil")
	}
}

// ── Interference ─────────────────────────────────────────────────────────────

// For a 2-state Markov chain with Γ = [[p, 1-q],[1-p, q]], the Chapman-
// Kolmogorov equation holds exactly: Δ = Γ(t←t₀) − Γ(t←t')·Γ(t'←t₀) = 0.
//
// Concretely, with p = 0.8, q = 0.6:
//
//	Γ·Γ = [[0.8,0.2],[0.2,0.8]]·[[0.8,0.2],[0.2,0.8]]
//	     = [[0.8²+0.2², 2·0.8·0.2],[2·0.2·0.8, 0.8²+0.2²]]
//	     = [[0.68, 0.32],[0.32, 0.68]]
//
// And the two-step kernel for the same chain is [[0.68,0.32],[0.32,0.68]].
func TestInterference_MarkovChainIsZero(t *testing.T) {
	gamma, _ := stochastic.NewTransitionMatrix([][]float64{
		{0.8, 0.2},
		{0.2, 0.8},
	})
	// Two-step kernel from same chain: Γ² computed analytically.
	// Γ[0,0]² + Γ[0,1]·Γ[1,0] = 0.64 + 0.04 = 0.68.
	gamma2, _ := stochastic.NewTransitionMatrix([][]float64{
		{0.68, 0.32},
		{0.32, 0.68},
	})
	delta, err := stochastic.Interference(gamma2, gamma, gamma)
	if err != nil {
		t.Fatalf("Interference error: %v", err)
	}
	if !delta.IsZero(1e-9) {
		t.Errorf("Markov chain interference should be zero; ‖Δ‖_F = %g", delta.FrobeniusNorm())
	}
}

// Qubit indivisibility.
//
// For a 2-state qubit, the transition matrix corresponding to a rotation by
// angle θ is the Born-rule matrix of the unitary U(θ):
//
//	Γ(θ) = [[cos²θ, sin²θ],
//	         [sin²θ, cos²θ]]
//
// Take t₀ = 0, t' corresponding to θ = π/4, and t to θ = π/2:
//
//	Γ(π/4) = [[1/2, 1/2], [1/2, 1/2]]
//	Γ(π/2) = [[0,   1  ], [1,   0  ]]
//
// Chapman-Kolmogorov would require Γ(π/2) = Γ(π/4)·Γ(π/4) = [[1/2,1/2],[1/2,1/2]],
// but [[0,1],[1,0]] ≠ [[1/2,1/2],[1/2,1/2]].
//
// The interference matrix is:
//
//	Δ = [[0,1],[1,0]] − [[1/2,1/2],[1/2,1/2]] = [[-1/2,1/2],[1/2,-1/2]]
//
// with Frobenius norm ‖Δ‖_F = 1.
func TestInterference_QubitIndivisibility(t *testing.T) {
	// Γ(π/4): uniform column-stochastic.
	gammaPi4, _ := stochastic.NewTransitionMatrix([][]float64{
		{0.5, 0.5},
		{0.5, 0.5},
	})
	// Γ(π/2): the bit-flip permutation matrix.
	gammaPi2, _ := stochastic.NewTransitionMatrix([][]float64{
		{0.0, 1.0},
		{1.0, 0.0},
	})

	delta, err := stochastic.Interference(gammaPi2, gammaPi4, gammaPi4)
	if err != nil {
		t.Fatalf("Interference error: %v", err)
	}

	// The interference should be non-zero.
	if delta.IsZero(1e-6) {
		t.Error("qubit interference should be non-zero")
	}

	// ‖Δ‖_F = 1.
	if !nearlyEqual(delta.FrobeniusNorm(), 1.0, 1e-9) {
		t.Errorf("‖Δ‖_F = %g, want 1.0", delta.FrobeniusNorm())
	}

	// MaxAbsEntry = 1/2.
	if !nearlyEqual(delta.MaxAbsEntry(), 0.5, tol) {
		t.Errorf("MaxAbsEntry = %g, want 0.5", delta.MaxAbsEntry())
	}

	// Individual entries: Δ[0,0] = -1/2, Δ[0,1] = 1/2.
	if !nearlyEqual(delta.At(0, 0), -0.5, tol) {
		t.Errorf("Δ[0,0] = %g, want -0.5", delta.At(0, 0))
	}
	if !nearlyEqual(delta.At(0, 1), 0.5, tol) {
		t.Errorf("Δ[0,1] = %g, want 0.5", delta.At(0, 1))
	}
}

func TestChapmanKolmogorov_MarkovChain(t *testing.T) {
	gamma, _ := stochastic.NewTransitionMatrix([][]float64{
		{0.8, 0.2},
		{0.2, 0.8},
	})
	gamma2, _ := stochastic.NewTransitionMatrix([][]float64{
		{0.68, 0.32},
		{0.32, 0.68},
	})
	ok, err := stochastic.ChapmanKolmogorov(gamma2, gamma, gamma, 1e-9)
	if err != nil {
		t.Fatalf("ChapmanKolmogorov error: %v", err)
	}
	if !ok {
		t.Error("Markov chain should satisfy Chapman-Kolmogorov")
	}
}

func TestChapmanKolmogorov_QubitFails(t *testing.T) {
	gammaPi4, _ := stochastic.NewTransitionMatrix([][]float64{
		{0.5, 0.5},
		{0.5, 0.5},
	})
	gammaPi2, _ := stochastic.NewTransitionMatrix([][]float64{
		{0.0, 1.0},
		{1.0, 0.0},
	})
	ok, err := stochastic.ChapmanKolmogorov(gammaPi2, gammaPi4, gammaPi4, 1e-6)
	if err != nil {
		t.Fatalf("ChapmanKolmogorov error: %v", err)
	}
	if ok {
		t.Error("qubit should NOT satisfy Chapman-Kolmogorov")
	}
}

// ── TensorProduct ─────────────────────────────────────────────────────────────
//
// Γ^A ⊗ Γ^B with:
//
//	Γ^A = [[0.7, 0.4], [0.3, 0.6]],   Γ^B = [[0.5, 0.2], [0.5, 0.8]]
//
// Joint index: (i_A, i_B) → 2·i_A + i_B.
//
//	Γ^{AB}[0,0] = Γ^A[0,0]·Γ^B[0,0] = 0.7·0.5 = 0.35
//	Γ^{AB}[1,0] = Γ^A[0,0]·Γ^B[1,0] = 0.7·0.5 = 0.35
//	Γ^{AB}[2,0] = Γ^A[1,0]·Γ^B[0,0] = 0.3·0.5 = 0.15
//	Γ^{AB}[3,0] = Γ^A[1,0]·Γ^B[1,0] = 0.3·0.5 = 0.15  (column sums to 1)

func TestTensorProduct(t *testing.T) {
	a, _ := stochastic.NewTransitionMatrix([][]float64{
		{0.7, 0.4},
		{0.3, 0.6},
	})
	b, _ := stochastic.NewTransitionMatrix([][]float64{
		{0.5, 0.2},
		{0.5, 0.8},
	})

	joint, err := stochastic.TensorProduct(a, b)
	if err != nil {
		t.Fatalf("TensorProduct error: %v", err)
	}
	if joint.Dims() != 4 {
		t.Fatalf("Dims = %d, want 4", joint.Dims())
	}

	checkColStochastic(t, joint)

	// Spot-check specific entries.
	cases := []struct {
		i, j int
		want  float64
	}{
		{0, 0, 0.7 * 0.5}, // (0A,0B) ← (0A,0B)
		{1, 0, 0.7 * 0.5}, // (0A,1B) ← (0A,0B)
		{2, 0, 0.3 * 0.5}, // (1A,0B) ← (0A,0B)
		{3, 0, 0.3 * 0.5}, // (1A,1B) ← (0A,0B)
		{0, 1, 0.7 * 0.2}, // (0A,0B) ← (0A,1B)
		{1, 1, 0.7 * 0.8}, // (0A,1B) ← (0A,1B)
		{2, 3, 0.6 * 0.2}, // (1A,0B) ← (1A,1B): Γ^A[1,1]·Γ^B[0,1]
		{3, 3, 0.6 * 0.8}, // (1A,1B) ← (1A,1B)
	}
	for _, c := range cases {
		got := joint.At(c.i, c.j)
		if !nearlyEqual(got, c.want, tol) {
			t.Errorf("joint[%d,%d] = %g, want %g", c.i, c.j, got, c.want)
		}
	}
}

// ── MarginalDistA/B ───────────────────────────────────────────────────────────

func TestMarginalDist(t *testing.T) {
	// Joint distribution: (0A,0B)=0.3, (0A,1B)=0.2, (1A,0B)=0.1, (1A,1B)=0.4.
	joint, _ := stochastic.NewProbDist([]float64{0.3, 0.2, 0.1, 0.4})

	pA, err := stochastic.MarginalDistA(joint, 2, 2)
	if err != nil {
		t.Fatalf("MarginalDistA error: %v", err)
	}
	// p^A[0] = 0.3+0.2 = 0.5, p^A[1] = 0.1+0.4 = 0.5.
	if !nearlyEqual(pA.At(0), 0.5, tol) {
		t.Errorf("p^A[0] = %g, want 0.5", pA.At(0))
	}
	if !nearlyEqual(pA.At(1), 0.5, tol) {
		t.Errorf("p^A[1] = %g, want 0.5", pA.At(1))
	}

	pB, err := stochastic.MarginalDistB(joint, 2, 2)
	if err != nil {
		t.Fatalf("MarginalDistB error: %v", err)
	}
	// p^B[0] = 0.3+0.1 = 0.4, p^B[1] = 0.2+0.4 = 0.6.
	if !nearlyEqual(pB.At(0), 0.4, tol) {
		t.Errorf("p^B[0] = %g, want 0.4", pB.At(0))
	}
	if !nearlyEqual(pB.At(1), 0.6, tol) {
		t.Errorf("p^B[1] = %g, want 0.6", pB.At(1))
	}
}

// ── IsSeparable / FactorA / FactorB ──────────────────────────────────────────

func TestIsSeparable_trulyFactored(t *testing.T) {
	a, _ := stochastic.NewTransitionMatrix([][]float64{
		{0.7, 0.4},
		{0.3, 0.6},
	})
	b, _ := stochastic.NewTransitionMatrix([][]float64{
		{0.5, 0.2},
		{0.5, 0.8},
	})
	joint, err := stochastic.TensorProduct(a, b)
	if err != nil {
		t.Fatalf("TensorProduct: %v", err)
	}
	sep, err := stochastic.IsSeparable(joint, 2, 2, 1e-9)
	if err != nil {
		t.Fatalf("IsSeparable error: %v", err)
	}
	if !sep {
		t.Error("TensorProduct joint should be separable")
	}
}

func TestFactorA_roundtrip(t *testing.T) {
	a, _ := stochastic.NewTransitionMatrix([][]float64{
		{0.7, 0.4},
		{0.3, 0.6},
	})
	b, _ := stochastic.NewTransitionMatrix([][]float64{
		{0.5, 0.2},
		{0.5, 0.8},
	})
	joint, _ := stochastic.TensorProduct(a, b)

	fA, err := stochastic.FactorA(joint, 2, 2, 1e-9)
	if err != nil {
		t.Fatalf("FactorA error: %v", err)
	}
	for i := 0; i < 2; i++ {
		for j := 0; j < 2; j++ {
			if !nearlyEqual(fA.At(i, j), a.At(i, j), 1e-9) {
				t.Errorf("FactorA[%d,%d] = %g, want %g", i, j, fA.At(i, j), a.At(i, j))
			}
		}
	}
}

func TestFactorB_roundtrip(t *testing.T) {
	a, _ := stochastic.NewTransitionMatrix([][]float64{
		{0.7, 0.4},
		{0.3, 0.6},
	})
	b, _ := stochastic.NewTransitionMatrix([][]float64{
		{0.5, 0.2},
		{0.5, 0.8},
	})
	joint, _ := stochastic.TensorProduct(a, b)

	fB, err := stochastic.FactorB(joint, 2, 2, 1e-9)
	if err != nil {
		t.Fatalf("FactorB error: %v", err)
	}
	for i := 0; i < 2; i++ {
		for j := 0; j < 2; j++ {
			if !nearlyEqual(fB.At(i, j), b.At(i, j), 1e-9) {
				t.Errorf("FactorB[%d,%d] = %g, want %g", i, j, fB.At(i, j), b.At(i, j))
			}
		}
	}
}
