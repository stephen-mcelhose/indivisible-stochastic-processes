---
title: "The Stochastic-Quantum Theorem"
tags: [stochastic, quantum, theorem, proof, unistochastic, indivisibility, dynamical-systems, configuration-space, hilbert-space, born-rule, complex-numbers, kraus-decomposition, stinespring, quantum-computing, non-markovian]
sources: [https://arxiv.org/pdf/2309.03085]
updated: 2026-08-05
---

# The Stochastic-Quantum Theorem

Barandes (2023, arXiv:2309.03085) states and proves a new theorem — the **Stochastic-Quantum
Theorem** — establishing that every indivisible stochastic process can be embedded as a subsystem
of a unistochastic process. Because unistochastic processes are exactly quantum systems with
unitary time evolution, the theorem shows that all quantum systems (in finite dimensions) are
indivisible stochastic processes, and conversely.

This paper is the **formal mathematical companion** to
[[The Stochastic-Quantum Correspondence]] (arXiv:2302.10778), which provides the physical
interpretation and applications. Where 2302.10778 introduces the correspondence and applies it
to interference, decoherence, entanglement, and measurement, 2309.03085 provides the rigorous
proof infrastructure, introduces a full hierarchy of dynamical structures, and states the theorem
precisely. The later [[Barandes: Quantum Systems as Indivisible Stochastic Processes]]
(arXiv:2507.21192) is the synthesis and update.

## Motivation: generalising dynamical systems

The paper begins by observing that the standard definition of a **dynamical system** is too
restrictive: it assumes both **Markovianity** (the dynamics can be composed through intermediate
times) and **homogeneity** (the transition map depends only on elapsed time, not on absolute
times). Barandes introduces a hierarchy of progressively more general structures.

### Hierarchy of deterministic structures

**Markovian-homogeneous dynamical system** (= standard textbook dynamical system):
- Tuple (X, T, f) where X is the state space, T is times forming a monoid.
- Transition map: fₜ : X → X.
- **Homogeneity**: fₜ₊ₜ′ = fₜ ∘ fₜ′.
- Every such system has invertible time-step maps.

**Indivisible dynamical system**:
- Tuple (X, T, f) with target times T and conditioning times T₀ ⊂ T.
- Transition maps fₜ←ₜ₀ : X → X defined only from conditioning times to target times.
- **No homogeneity assumed**: fₜ←ₜ₀ need not factorise through intermediate times.
- Generalises standard dynamical systems; includes non-invertible and time-inhomogeneous cases.

What most references call a "dynamical system" is what this paper calls a
"Markovian-homogeneous dynamical system." An indivisible dynamical system is the strictly more
general class.

### Why "configuration" not "state"

In Hamiltonian classical mechanics, a "state" includes both positions and momenta, enabling
first-order deterministic laws. For a stochastic process, momenta may not be well-defined in the
absence of a trajectory. The more basic notion — a static arrangement of things — is a
**configuration**. Hence the use of "configuration space" C throughout.

## Indivisible stochastic processes — formal definition

An **indivisible stochastic process** is a tuple:

```
(C, T, T₀, Γ, p, A)
```

- **C** = configuration space, a finite set {1, …, N} of ontic states.
- **T** = set of target times (includes initial time 0).
- **T₀ ⊂ T** = set of conditioning times (includes 0; typically a sparse subset of T).
- **Γ** = transition map: Γᵢⱼ(t ← t₀) = p(i, t | j, t₀) ∈ [0,1].
  - Normalisation: Σᵢ Γᵢⱼ(t ← t₀) = 1.
  - Trivialization: Γᵢⱼ(t₀ ← t₀) = δᵢⱼ.
  - **Divisibility condition**: for t ∈ T and t′ ∈ T₀:
    ```
    Γᵢⱼ(t ← t₀) = Σₖ Γᵢₖ(t ← t′) · Γₖⱼ(t′ ← t₀)
    ```
    This holds only between conditioning times. For generic intermediate times t′ ∉ T₀,
    the transition matrix does not factorise — the process is indivisible.
- **p** = standalone probability distribution: pᵢ(t) ∈ [0,1], Σᵢ pᵢ(t) = 1.
  - Law of total probability: pᵢ(t) = Σⱼ Γᵢⱼ(t ← 0) pⱼ(0).
  - Only pⱼ(0) are freely adjustable; all other pᵢ(t) are determined by Γ.
- **A** = maximal algebra of random variables: maps A : C × T → ℝ.

**Key point about T₀**: conditioning times are exactly the times at which the process is divisible.
These coincide with division events (environment-induced decoherence events) in the physical
picture. See [[The Stochastic-Quantum Correspondence]] §3.7 and [[Temporal Divisibility]].

**Key point about non-Markovianity**: an indivisible stochastic process is generically
non-Markovian — it does not satisfy the homogeneity property Γᵢⱼ(t ← 0) = Σₖ Γᵢₖ(t″ ← 0)
Γₖⱼ(t′ ← 0) for arbitrary target times t″. The traditional notion of non-Markovianity (requiring
higher-order conditional probabilities) is distinct; the indivisible process is an equivalence class
of such non-Markovian models, all sharing the same transition map.

## Unistochastic processes

A transition matrix Γ(t ← 0) is **unistochastic** if there exists a unitary matrix U(t ← 0) such
that:

```
Γᵢⱼ(t ← 0) = |Uᵢⱼ(t ← 0)|²       (eq. 68)
```

Properties:
- Every unistochastic matrix is **doubly stochastic** (rows and columns both sum to 1).
  Proof: Σᵢ |Uᵢⱼ|² = [U†U]ⱼⱼ = 1 and Σⱼ |Uᵢⱼ|² = [UU†]ᵢᵢ = 1.
- **Not all doubly stochastic matrices are unistochastic** (e.g., the 3×3 matrix ⅓·(all ones)
  cannot be written as |Uᵢⱼ|² for any unitary U — provably not unistochastic).
- All 2×2 doubly stochastic matrices are unistochastic (provable by direct construction).
- An **orthostochastic** matrix uses |Oᵢⱼ|² where O is real-orthogonal; every orthostochastic
  matrix is unistochastic but not conversely (3×3 counterexample given in the paper).

A process is a **unistochastic process** if its transition matrix is unistochastic at every target
time t. The central claim: every indivisible stochastic process reduces (up to dilation) to a
unistochastic process.

## The Stochastic-Quantum Theorem

```
The Stochastic-Quantum Theorem (eq. 69):
Every indivisible stochastic process
can be regarded as a subsystem of a
unistochastic process.
```

Equivalently: every indivisible stochastic process (C, T, T₀, Γ, p, A) can be embedded in a
dilated unistochastic process (C̃, T̃, T̃₀, Γ̃, p̃, Ã) where the dilated system's configuration
space is C̃ = C × C′ (C′ = ancilla space of size N′ ≤ N²) and the dilated transition matrix
Γ̃ᵢᵢ′,ⱼⱼ′(t ← 0) is unistochastic, recovering the original Γᵢⱼ(t ← 0) by marginalising over the
ancilla index i′.

The combined system dimension is Ñ = N · N′ ≤ N³.

## Proof sketch

**Step 1 — Write Γᵢⱼ = |Θᵢⱼ|²**: Every non-negative real number is the modulus-square of a
complex number. So for each transition probability Γᵢⱼ(t ← 0) ≥ 0, define (non-uniquely):

```
Γᵢⱼ(t ← 0) = |Θᵢⱼ(t ← 0)|²
```

This is an identity, not a postulate. The N×N matrix Θ(t ← 0) is the **time-evolution operator**
(or "potential matrix"); it satisfies the summation condition Σᵢ |Θᵢⱼ|² = 1.

**Step 2 — Construct the Hilbert space**: H = ℂᴺ with standard inner product v†w and
configuration basis e₁, …, eₙ. Configuration projectors Pᵢ = eᵢeᵢ† form a projection-valued
measure (PVM).

**Step 3 — The dictionary**: From Γᵢⱼ = |Θᵢⱼ|²:

```
Γᵢⱼ(t ← 0) = tr( Θ†(t ← 0) · Pᵢ · Θ(t ← 0) · Pⱼ )       (eq. 81)
```

This is the **dictionary** translating between stochastic and Hilbert-space representations.

**Step 4 — Density matrix**: Inserting the dictionary into the law of total probability yields:

```
pᵢ(t) = tr(Pᵢ · ρ(t))
```

where the density matrix evolves as ρ(t) = Θ(t ← 0) ρ(0) Θ†(t ← 0), and the initial density
matrix ρ(0) = diag(p₁(0), …, pₙ(0)) is diagonal. The linearity of the law of total probability
directly **explains the linearity of quantum time evolution**.

**Step 5 — Kraus decomposition**: For any Θ(t ← 0) satisfying the column-normalization
condition Σᵢ |Θᵢⱼ|² = 1, there exist N Kraus matrices Kβ (β = 1, …, N) such that:

```
Γᵢⱼ(t ← 0) = Σβ |Kβ,ᵢⱼ(t ← 0)|²
```

Kraus decompositions underlie quantum channels (completely positive trace-preserving maps) in
quantum information theory.

**Step 6 — Stinespring dilation**: Given the Kraus matrices, the Stinespring dilation theorem
produces an Ñ × Ñ unitary matrix Ũ(t ← 0) on the dilated space H̃ = H ⊗ H′ such that:

```
Γ̃ᵢᵢ′,ⱼⱼ′(t ← 0) = |Ũᵢᵢ′,ⱼⱼ′(t ← 0)|²
```

and the original transition matrix is recovered by marginalising over the ancilla:

```
Σᵢ′ Γ̃ᵢᵢ′,ⱼⱼ′(t ← 0) = Γᵢⱼ(t ← 0)       (for any j′ ∈ C′)
```

This establishes the dilated system as a **unistochastic process** containing the original
indivisible stochastic process as a subsystem. QED.

## Corollaries: quantum axioms as outputs of the theorem

The proof makes several conventionally postulated features of quantum theory into **theorems**:

| Quantum axiom (standard)              | How it arises from the theorem                                                              |
|---------------------------------------|---------------------------------------------------------------------------------------------|
| **Hilbert spaces over ℂ**             | Any Γᵢⱼ ≥ 0 admits a complex Θᵢⱼ with Γᵢⱼ = \|Θᵢⱼ\|². Unistochastic ≠ orthostochastic in general, so ℂ is necessary. |
| **Linear time evolution**             | Linearity of the law of total probability pᵢ(t) = Σⱼ Γᵢⱼ pⱼ(0) implies linearity of ρ(t) = Θρ(0)Θ†. |
| **Unitary time evolution**            | Stinespring dilation forces the dilated time-evolution operator to be unitary. |
| **Born rule**                         | pᵢ(t) = tr(Pᵢρ(t)) = Σⱼ \|Uᵢⱼ\|² pⱼ(0) is the Born rule, derived from Γᵢⱼ = \|Uᵢⱼ\|². |
| **Non-commuting observables**         | The full noncommutative algebra of observables (emergeables) is accessible via measuring devices with division events (shown in 2302.10778). |

The complex numbers are necessary because unistochastic matrices are not in general
orthostochastic. A 3×3 example: the matrix (1/3)(all-ones matrix) is unistochastic via the DFT
unitary but is not orthostochastic. Even if the transition matrix happens to be orthostochastic,
using complex-number Hilbert spaces is convenient (spectral decompositions, Hamiltonians, etc.)
and does not lose generality — the algebraic structure of ℂ is preserved in any real
representation via a real subalgebra.

## Classical physics as a special case

Discrete deterministic dynamics (a Markovian-homogeneous dynamical system) are already
unistochastic. If the dynamics is described by a permutation matrix Σ, then Σ is unitary (since
Σ†Σ = I for permutation matrices), and |Σᵢⱼ|² = Σᵢⱼ (since entries are 0s and 1s). So Γ = Σ
is immediately unistochastic. This means classical deterministic dynamics are the trivial case of
the stochastic-quantum theorem — they trivially satisfy it without requiring dilation.

One can also construct a continuous-time interpolation: if Σ = V†DV is the eigendecomposition
(with eigenvalues exp(iθₘ)), then Σᵗ/δᵗ ≡ V†Dᵗ/δᵗV is a well-defined unitary for any real t,
and defines a continuous-time unistochastic process. This analytical continuation introduces
non-trivial stochasticity between discrete time steps, and the associated Hamiltonian has energy
eigenvalues Eₘ = -ℏθₘ/δt.

## Quantum computing implications

The theorem has a direct implication for quantum computing. What gives a quantum computer
its potential advantage over classical computers is that its dynamical laws are **indivisible** — and
therefore extremely non-Markovian. Classical computers implement divisible (Markovian)
dynamics; quantum computers access the full class of indivisible stochastic dynamics.

From this perspective:
- A quantum computer can simulate **any** indivisible stochastic process by selecting an
  appropriate Hilbert space and unitary evolution operator.
- This potentially opens novel applications for quantum computing in simulating highly
  non-Markovian processes (turbulence, biological networks, financial models) that are
  intractable on classical computers.

## Connection to Koopman-von Neumann formalism

The paper mentions the Koopman-von Neumann (KvN) formalism (Koopman 1931, von Neumann
1932), which reformulates **classical Hamiltonian mechanics** using Hilbert spaces and unitary
operators. The history of such Hilbert-space formulations of classical physics is treated in
a companion paper by Barandes (arXiv 2025, *European Physical Journal H*). The stochastic-quantum
theorem is a far more general result: where KvN applies only to classical Hamiltonian systems,
the stochastic-quantum theorem applies to all indivisible stochastic processes, encompassing both
classical and quantum dynamics.

## Relation to 2302.10778 and 2507.21192

| Paper          | Role                                                                                          |
|----------------|-----------------------------------------------------------------------------------------------|
| 2302.10778     | Physical correspondence: applies to interference, decoherence, entanglement, measurement, category problem. Introduces division events, emergeables, beables. |
| **2309.03085** | **Formal theorem: proves that every indivisible stochastic process embeds in a unistochastic process. Introduces the full hierarchy of dynamical structures. Derives ℂ, Hilbert space, unitarity, Born rule as outputs.** |
| 2507.21192     | Synthesis and update: streamlined presentation, philosophical consolidation, incorporates material removed from 2302.10778. |

## Key points

- The **Stochastic-Quantum Theorem**: every indivisible stochastic process is a subsystem of a
  unistochastic process. Proved via Kraus decomposition + Stinespring dilation.
- An indivisible stochastic process is formally defined as the tuple (C, T, T₀, Γ, p, A), where
  T₀ ⊂ T are conditioning times (division events) and generic target times t ∉ T₀ are indivisible.
- Hilbert spaces, complex numbers, linearity, unitarity, and Born rule are **theorems**, not axioms.
- Complex numbers are necessary: unistochastic ≠ orthostochastic in general (3×3 case).
- Linearity of QM follows from linearity of the law of total probability.
- Classical deterministic dynamics (permutation matrices) trivially satisfy the theorem — they
  are already unistochastic without any dilation.
- Quantum computing advantage = access to indivisible (highly non-Markovian) dynamics.
- Any indivisible stochastic process can be simulated on a quantum computer.

## Sources

- Barandes, J.A. (2023). "The Stochastic-Quantum Theorem." arXiv:2309.03085. https://arxiv.org/pdf/2309.03085
- raw: wiki/raw/stochastic-quantum-theorem.pdf
