package stochastic

import (
	"fmt"
	"math"

	"gonum.org/v1/gonum/mat"
)

// TensorProduct returns the Kronecker product Γ^A ⊗ Γ^B, the joint transition
// matrix for two causally independent systems A and B.
//
// Index encoding: joint configuration (i_A, i_B) maps to i_A·nB + i_B.
//
// The joint entry is:
//
//	Γ^{AB}_{(i_A,i_B),(j_A,j_B)} = Γ^A_{i_A,j_A} · Γ^B_{i_B,j_B}
//
// A joint system whose transition matrix factors this way is called causally
// independent (or separable in the classical sense). See arXiv:2402.16935.
func TensorProduct(a, b TransitionMatrix) (TransitionMatrix, error) {
	nA, nB := a.n, b.n
	n := nA * nB
	out := mat.NewDense(n, n, nil)
	for iA := 0; iA < nA; iA++ {
		for iB := 0; iB < nB; iB++ {
			for jA := 0; jA < nA; jA++ {
				for jB := 0; jB < nB; jB++ {
					out.Set(iA*nB+iB, jA*nB+jB, a.m.At(iA, jA)*b.m.At(iB, jB))
				}
			}
		}
	}
	return TransitionMatrix{m: out, n: n}, nil
}

// MarginalDistA returns the marginal distribution of system A from a joint
// distribution p over A⊗B with dim(A) = nA and dim(B) = nB.
//
//	p^A_{i_A} = Σ_{i_B} p_{(i_A, i_B)}
func MarginalDistA(p ProbDist, nA, nB int) (ProbDist, error) {
	if p.Len() != nA*nB {
		return ProbDist{}, fmt.Errorf(
			"ProbDist length %d does not match nA·nB = %d·%d = %d",
			p.Len(), nA, nB, nA*nB,
		)
	}
	data := make([]float64, nA)
	for iA := 0; iA < nA; iA++ {
		for iB := 0; iB < nB; iB++ {
			data[iA] += p.At(iA*nB + iB)
		}
	}
	return ProbDist{vec: mat.NewVecDense(nA, data)}, nil
}

// MarginalDistB returns the marginal distribution of system B from a joint
// distribution p over A⊗B with dim(A) = nA and dim(B) = nB.
//
//	p^B_{i_B} = Σ_{i_A} p_{(i_A, i_B)}
func MarginalDistB(p ProbDist, nA, nB int) (ProbDist, error) {
	if p.Len() != nA*nB {
		return ProbDist{}, fmt.Errorf(
			"ProbDist length %d does not match nA·nB = %d·%d = %d",
			p.Len(), nA, nB, nA*nB,
		)
	}
	data := make([]float64, nB)
	for iA := 0; iA < nA; iA++ {
		for iB := 0; iB < nB; iB++ {
			data[iB] += p.At(iA*nB + iB)
		}
	}
	return ProbDist{vec: mat.NewVecDense(nB, data)}, nil
}

// IsSeparable reports whether joint ≈ Γ^A ⊗ Γ^B for some column-stochastic
// Γ^A (nA×nA) and Γ^B (nB×nB), within tol (max-element norm).
//
// The candidate factors are extracted via FactorA and FactorB and then
// verified by recomposing the Kronecker product.
func IsSeparable(joint TransitionMatrix, nA, nB int, tol float64) (bool, error) {
	fA, err := FactorA(joint, nA, nB, tol)
	if err != nil {
		return false, err
	}
	fB, err := FactorB(joint, nA, nB, tol)
	if err != nil {
		return false, err
	}
	recomposed, err := TensorProduct(fA, fB)
	if err != nil {
		return false, err
	}
	n := nA * nB
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			if math.Abs(joint.At(i, j)-recomposed.At(i, j)) > tol {
				return false, nil
			}
		}
	}
	return true, nil
}

// FactorA extracts the A-factor Γ^A from a separable joint transition matrix
// joint = Γ^A ⊗ Γ^B with dim(A) = nA and dim(B) = nB.
//
// Uses the identity: Γ^A_{i_A,j_A} = Σ_{i_B} Γ^{AB}_{(i_A·nB+i_B),(j_A·nB+0)},
// which follows from the column-stochastic property of Γ^B: Σ_{i_B} Γ^B_{i_B,0} = 1.
//
// Returns an error if joint does not have the expected dimension nA·nB × nA·nB
// or if the extracted Γ^A fails the column-stochastic check within tol.
func FactorA(joint TransitionMatrix, nA, nB int, tol float64) (TransitionMatrix, error) {
	if joint.n != nA*nB {
		return TransitionMatrix{}, fmt.Errorf(
			"joint dimension %d does not match nA·nB = %d·%d = %d",
			joint.n, nA, nB, nA*nB,
		)
	}
	out := mat.NewDense(nA, nA, nil)
	for jA := 0; jA < nA; jA++ {
		for iA := 0; iA < nA; iA++ {
			// Sum Γ^{AB}_{(iA,iB),(jA,0)} over iB — marginalises out B.
			sum := 0.0
			for iB := 0; iB < nB; iB++ {
				sum += joint.At(iA*nB+iB, jA*nB+0)
			}
			out.Set(iA, jA, sum)
		}
	}
	g := TransitionMatrix{m: out, n: nA}
	if err := g.checkValid(tol); err != nil {
		return TransitionMatrix{}, fmt.Errorf("FactorA: extracted matrix is not column-stochastic: %w", err)
	}
	return g, nil
}

// FactorB extracts the B-factor Γ^B from a separable joint transition matrix
// joint = Γ^A ⊗ Γ^B with dim(A) = nA and dim(B) = nB.
//
// Uses the identity: Γ^B_{i_B,j_B} = Σ_{i_A} Γ^{AB}_{(i_A·nB+i_B),(0·nB+j_B)},
// which follows from the column-stochastic property of Γ^A: Σ_{i_A} Γ^A_{i_A,0} = 1.
//
// Returns an error if joint does not have the expected dimension or if the
// extracted Γ^B fails the column-stochastic check within tol.
func FactorB(joint TransitionMatrix, nA, nB int, tol float64) (TransitionMatrix, error) {
	if joint.n != nA*nB {
		return TransitionMatrix{}, fmt.Errorf(
			"joint dimension %d does not match nA·nB = %d·%d = %d",
			joint.n, nA, nB, nA*nB,
		)
	}
	out := mat.NewDense(nB, nB, nil)
	for jB := 0; jB < nB; jB++ {
		for iB := 0; iB < nB; iB++ {
			// Sum Γ^{AB}_{(iA,iB),(0,jB)} over iA — marginalises out A.
			sum := 0.0
			for iA := 0; iA < nA; iA++ {
				sum += joint.At(iA*nB+iB, 0*nB+jB)
			}
			out.Set(iB, jB, sum)
		}
	}
	g := TransitionMatrix{m: out, n: nB}
	if err := g.checkValid(tol); err != nil {
		return TransitionMatrix{}, fmt.Errorf("FactorB: extracted matrix is not column-stochastic: %w", err)
	}
	return g, nil
}
