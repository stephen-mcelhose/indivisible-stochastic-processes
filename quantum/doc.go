// Package quantum implements Layer 3 of the ISP framework.
//
// This package provides the Hilbert-space objects — density matrices, unitary
// operators, quantum channels — and the maps to and from Layer 1:
//
//   - Born rule: ρ, U ↦ Γ where Γᵢⱼ = |Uᵢⱼ|² (unistochastic)
//   - Born rule for channels: ρ, 𝒩 ↦ Γ where Γᵢⱼ = Tr[|i⟩⟨i| 𝒩(|j⟩⟨j|)]
//   - Partial trace: ρ^{AB} ↦ ρ^A = Tr_B[ρ^{AB}] (quantum analog of Trace)
//   - Stinespring dilation: lift a CP map to a unitary on a larger space
//
// The Barandes stochastic-quantum theorem (arXiv:2309.03085) states that
// every finite-dimensional quantum system with a fixed basis induces an
// indivisible stochastic process, and conversely every ISP with a complex
// amplitude structure arises from some quantum system.
//
// Not yet implemented.
package quantum
