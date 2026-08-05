// Package unistochastic implements Layer 2 of the ISP framework.
//
// A transition matrix Γ is unistochastic if it arises as the Born-rule
// matrix of a unitary U:
//
//	Γᵢⱼ = |Uᵢⱼ|²
//
// Every unistochastic matrix is doubly stochastic (Birkhoff's theorem says
// the converse holds for n≤2 but fails for n≥3).  The unistochastic matrices
// are the column-stochastic matrices that can be "lifted" to a complex unitary,
// forming the bridge between Layer 1 (classical) and Layer 3 (quantum).
//
// Not yet implemented.
package unistochastic
