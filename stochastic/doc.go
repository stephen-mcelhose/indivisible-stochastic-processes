// Package stochastic implements the foundational mathematical objects of the
// Barandes indivisible stochastic process (ISP) framework.
//
// # Overview
//
// This is Layer 1 of 4. The package is purely classical probability theory —
// no complex numbers, no Hilbert spaces. The higher layers (unistochastic,
// quantum, bell) build on this one.
//
// # Convention: column-stochastic matrices
//
// All transition matrices in this package are COLUMN-stochastic.
//
//	Γᵢⱼ(t←t₀) = P(configuration i at time t | configuration j at time t₀)
//
// Row i is the output (destination); column j is the input (source).
// Each column sums to one: Σᵢ Γᵢⱼ = 1 for all j.
//
// Marginalisation:  p(t) = Γ · p(t₀)
// Composition:      Γ(t←t₀) = Γ(t←t') · Γ(t'←t₀)   (left factor = later time)
//
// This is the convention used in Barandes (2023, 2025a, 2025b) and
// is consistent with gonum's mat.Dense.Mul(later, earlier).
//
// # The interference matrix
//
// The central observable for indivisibility is the InterferenceMatrix:
//
//	Δᵢⱼ(t, t', t₀) = Γᵢⱼ(t←t₀) − Σₖ Γᵢₖ(t←t') Γₖⱼ(t'←t₀)
//
// For any Markov chain Δ = 0 (Chapman-Kolmogorov holds at every triple of
// times). For an indivisible stochastic process Δ ≠ 0, and its Frobenius
// norm ‖Δ‖_F quantifies the degree of indivisibility.
//
// # References
//
//   - Barandes, J.A. (2023). arXiv:2302.10778
//   - Barandes, J.A. (2025a). arXiv:2309.03085 — the stochastic-quantum theorem
//   - Barandes, J.A. (2025b). arXiv:2602.01043 — deflationary account
//   - Barandes, J.A., Hasan, M., Kagan, M. (2025). arXiv:2512.18105
package stochastic
