// Package qubit demonstrates the simplest indivisible stochastic process:
// the 2-state qubit under rotation.
//
// # The setup
//
// A qubit in the |0⟩/|1⟩ basis undergoes a rotation by angle θ, described
// by the real unitary:
//
//	U(θ) = [[ cos θ,  −sin θ ],
//	         [ sin θ,   cos θ ]]
//
// The Born-rule transition matrix — the probability of finding the system in
// output basis state i given it started in state j — is:
//
//	Γ(θ)ᵢⱼ = |U(θ)ᵢⱼ|²
//	       = [[ cos²θ,  sin²θ ],
//	           [ sin²θ,  cos²θ ]]
//
// This is doubly stochastic (symmetric), so every column AND every row sums
// to 1.  The eigenvalues of Γ(θ) are 1 and cos(2θ).
//
// # Why the qubit is indivisible
//
// Consider three times: t₀ = 0, t' = π/4, t = π/2.
//
//	Γ(π/4) = [[ 1/2,  1/2 ],   (the fully mixed / "maximally noisy" kernel)
//	           [ 1/2,  1/2 ]]
//
//	Γ(π/2) = [[ 0,  1 ],       (the bit-flip permutation)
//	           [ 1,  0 ]]
//
// If this process were Markovian, the Chapman-Kolmogorov equation would give:
//
//	Γ(π/2) = Γ(π/4) · Γ(π/4) = [[ 1/2, 1/2 ], [ 1/2, 1/2 ]]
//
// But Γ(π/2) = [[0,1],[1,0]] ≠ [[1/2,1/2],[1/2,1/2]].
//
// The interference matrix is:
//
//	Δ = Γ(π/2) − Γ(π/4)·Γ(π/4)
//	  = [[ −1/2,  1/2 ],
//	     [  1/2, −1/2 ]]
//
// with Frobenius norm ‖Δ‖_F = 1.  This non-zero Δ is the hallmark of an
// indivisible stochastic process: it cannot be decomposed into a sequence
// of Markov steps at any intermediate time.
//
// # Physical interpretation
//
// The reason is purely quantum: U(π/4) sends |0⟩ into a superposition
// (|0⟩+|1⟩)/√2.  Measuring at t' would collapse this superposition and
// destroy the phase information needed to reach the pure flip U(π/2)|0⟩=|1⟩
// at time t.  The ISP framework captures this collapse-free, without any
// reference to wave-functions or measurement collapse — the indivisibility
// shows up directly as the non-zero interference matrix.
package qubit_test

import (
	"math"
	"testing"

	"github.com/stephen-mcelhose/indivisible-stochastic-processes/stochastic"
)

// gamma returns the Born-rule transition matrix for a rotation by angle θ:
//
//	Γ(θ) = [[ cos²θ, sin²θ ],
//	         [ sin²θ, cos²θ ]]
func gamma(theta float64) stochastic.TransitionMatrix {
	c2 := math.Cos(theta) * math.Cos(theta)
	s2 := math.Sin(theta) * math.Sin(theta)
	g, err := stochastic.NewTransitionMatrix([][]float64{
		{c2, s2},
		{s2, c2},
	})
	if err != nil {
		panic(err)
	}
	return g
}

const eps = 1e-12

func near(a, b float64) bool { return math.Abs(a-b) < eps }

// ── Structure of Γ(θ) ────────────────────────────────────────────────────────

// Γ(θ) is doubly stochastic: rows and columns both sum to 1.
func TestQubit_GammaIsDoublyStochastic(t *testing.T) {
	for _, theta := range []float64{0, math.Pi / 6, math.Pi / 4, math.Pi / 3, math.Pi / 2, math.Pi} {
		g := gamma(theta)
		if !g.IsDoublyStochastic(1e-12) {
			t.Errorf("Γ(%g) is not doubly stochastic", theta)
		}
	}
}

// Γ(0) = identity: a zero rotation leaves the system unchanged.
func TestQubit_GammaAt0IsIdentity(t *testing.T) {
	g := gamma(0)
	id := stochastic.IdentityTransition(2)
	for i := 0; i < 2; i++ {
		for j := 0; j < 2; j++ {
			if !near(g.At(i, j), id.At(i, j)) {
				t.Errorf("Γ(0)[%d,%d] = %g, want %g", i, j, g.At(i, j), id.At(i, j))
			}
		}
	}
}

// Γ(π/2) = [[0,1],[1,0]]: a 90° rotation is a bit-flip in the Born-rule picture.
func TestQubit_GammaAtPiOver2IsFlip(t *testing.T) {
	g := gamma(math.Pi / 2)
	flip := [2][2]float64{{0, 1}, {1, 0}}
	for i := 0; i < 2; i++ {
		for j := 0; j < 2; j++ {
			if !near(g.At(i, j), flip[i][j]) {
				t.Errorf("Γ(π/2)[%d,%d] = %g, want %g", i, j, g.At(i, j), flip[i][j])
			}
		}
	}
}

// Γ(π/4) = [[1/2,1/2],[1/2,1/2]]: a 45° rotation maximally mixes the output.
func TestQubit_GammaAtPiOver4IsUniform(t *testing.T) {
	g := gamma(math.Pi / 4)
	for i := 0; i < 2; i++ {
		for j := 0; j < 2; j++ {
			if !near(g.At(i, j), 0.5) {
				t.Errorf("Γ(π/4)[%d,%d] = %g, want 0.5", i, j, g.At(i, j))
			}
		}
	}
}

// ── Markov-consistent triple ──────────────────────────────────────────────────

// Three times at the SAME rotation angle are Markov-consistent: the
// Chapman-Kolmogorov equation holds for (2θ, θ, θ) — and more generally
// for (2θ, θ, θ) when the Born-rule matrix for 2θ equals Γ(θ)².
//
// Concretely, Γ(π/4)·Γ(π/4) = Γ(π/2):
//
//	[[1/2,1/2],[1/2,1/2]] · [[1/2,1/2],[1/2,1/2]] = [[1/2,1/2],[1/2,1/2]]
//
// Note: this is Γ(π/2) only in the sense that [[1/2,1/2],[1/2,1/2]] = Γ(π/4).
// The product Γ(θ)·Γ(θ) does NOT generally equal Γ(2θ) — which is exactly the
// content of indivisibility.
func TestQubit_UniformTimesUniformIsUniform(t *testing.T) {
	g := gamma(math.Pi / 4) // [[1/2,1/2],[1/2,1/2]]
	composed, err := g.Compose(g)
	if err != nil {
		t.Fatalf("Compose error: %v", err)
	}
	// Γ(π/4)·Γ(π/4) = [[1/2,1/2],[1/2,1/2]]
	for i := 0; i < 2; i++ {
		for j := 0; j < 2; j++ {
			if !near(composed.At(i, j), 0.5) {
				t.Errorf("(Γ(π/4)²)[%d,%d] = %g, want 0.5", i, j, composed.At(i, j))
			}
		}
	}
}

// ── Indivisibility demonstration ──────────────────────────────────────────────

// The core result: Γ(π/2) ≠ Γ(π/4)·Γ(π/4).
// Chapman-Kolmogorov FAILS for the triple (t₀=0, t'=π/4, t=π/2).
func TestQubit_ChapmanKolmogorovFails(t *testing.T) {
	gammaPi4 := gamma(math.Pi / 4)
	gammaPi2 := gamma(math.Pi / 2)

	ok, err := stochastic.ChapmanKolmogorov(gammaPi2, gammaPi4, gammaPi4, 1e-9)
	if err != nil {
		t.Fatalf("ChapmanKolmogorov error: %v", err)
	}
	if ok {
		t.Fatal("qubit should NOT satisfy Chapman-Kolmogorov at (π/2, π/4, 0)")
	}
}

// The interference matrix is Δ = [[-1/2,1/2],[1/2,-1/2]] with ‖Δ‖_F = 1.
func TestQubit_InterferenceMatrix(t *testing.T) {
	gammaPi4 := gamma(math.Pi / 4)
	gammaPi2 := gamma(math.Pi / 2)

	delta, err := stochastic.Interference(gammaPi2, gammaPi4, gammaPi4)
	if err != nil {
		t.Fatalf("Interference error: %v", err)
	}

	// Entries.
	want := [2][2]float64{{-0.5, 0.5}, {0.5, -0.5}}
	for i := 0; i < 2; i++ {
		for j := 0; j < 2; j++ {
			if !near(delta.At(i, j), want[i][j]) {
				t.Errorf("Δ[%d,%d] = %g, want %g", i, j, delta.At(i, j), want[i][j])
			}
		}
	}

	// Frobenius norm: sqrt(4 · (1/2)²) = sqrt(1) = 1.
	if !near(delta.FrobeniusNorm(), 1.0) {
		t.Errorf("‖Δ‖_F = %g, want 1.0", delta.FrobeniusNorm())
	}

	// The interference is clearly non-zero.
	if delta.IsZero(1e-6) {
		t.Error("interference matrix should not be zero")
	}
}

// ── The indivisibility is angle-dependent ─────────────────────────────────────

// For a rotation by θ, the interference between (2θ) and (θ+θ) vanishes
// exactly when the Born-rule matrices compose cleanly.  Check numerically for
// several angles that indivisibility is non-zero except at the trivial cases.
//
//	Δ(θ) = Γ(2θ) − Γ(θ)·Γ(θ)
//
// For the 2-state qubit, computing:
//
//	Γ(θ)·Γ(θ) = [[ cos⁴θ+sin⁴θ,  2sin²θcos²θ ],
//	               [ 2sin²θcos²θ,  cos⁴θ+sin⁴θ ]]
//	           = [[ 1−sin²(2θ)/2,  sin²(2θ)/2 ],
//	               [ sin²(2θ)/2,    1−sin²(2θ)/2 ]]
//
// while Γ(2θ) = [[ cos²(2θ), sin²(2θ) ], [ sin²(2θ), cos²(2θ) ]].
//
// The [0,0] entry of Δ(θ):
//
//	Δ[0,0] = cos²(2θ) − (1 − sin²(2θ)/2) = cos²(2θ) + sin²(2θ)/2 − 1
//	        = 1 − sin²(2θ) + sin²(2θ)/2 − 1 = −sin²(2θ)/2
//
// So ‖Δ‖_F = 0 iff sin(2θ) = 0, i.e., θ ∈ {0, π/2, π, …}.
func TestQubit_IndivisibilityVsAngle(t *testing.T) {
	cases := []struct {
		theta     float64
		wantZero  bool
		wantNorm  float64
	}{
		{0, true, 0},                         // trivial: no rotation
		{math.Pi / 4, false, 1.0},            // maximum indivisibility: sin(π/2)=1
		{math.Pi / 6, false, 0.75},           // sin²(π/3)·√2/2 = ...
		{math.Pi / 2, true, 0},               // full flip composed with itself
		{math.Pi, true, 0},                   // full 2π rotation
	}

	for _, tc := range cases {
		g := gamma(tc.theta)
		gDouble := gamma(2 * tc.theta)
		delta, err := stochastic.Interference(gDouble, g, g)
		if err != nil {
			t.Fatalf("θ=%g: Interference error: %v", tc.theta, err)
		}

		isZero := delta.IsZero(1e-10)
		if isZero != tc.wantZero {
			t.Errorf("θ=%g: IsZero = %v, want %v (‖Δ‖_F = %g)",
				tc.theta, isZero, tc.wantZero, delta.FrobeniusNorm())
		}

		if tc.wantNorm > 0 && !near(delta.FrobeniusNorm(), tc.wantNorm) {
			t.Errorf("θ=%g: ‖Δ‖_F = %g, want %g", tc.theta, delta.FrobeniusNorm(), tc.wantNorm)
		}
	}
}

// ── Stationary distribution ───────────────────────────────────────────────────

// Γ(θ) is doubly stochastic, so its stationary distribution is uniform.
// This holds for all θ except θ = 0 (identity, non-ergodic — skip).
func TestQubit_StationaryIsUniform(t *testing.T) {
	for _, theta := range []float64{math.Pi / 6, math.Pi / 4, math.Pi / 3, math.Pi / 2} {
		g := gamma(theta)
		pi, err := g.Stationary(1e-12, 10000)
		if err != nil {
			t.Fatalf("θ=%g: Stationary error: %v", theta, err)
		}
		for i := 0; i < 2; i++ {
			if !near(pi.At(i), 0.5) {
				t.Errorf("θ=%g: π[%d] = %g, want 0.5", theta, i, pi.At(i))
			}
		}
	}
}
