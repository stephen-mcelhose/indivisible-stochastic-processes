---
title: "A Deflationary Account of Quantum Theory and its Implications for the Complex Numbers"
tags: [deflationary, indivisible-interpretation, markovian-embedding, complex-numbers, strocchi-heslot, wave-function, stochastic-quantum-correspondence, pseudo-quaternions, non-markovian, foundations]
sources: [https://arxiv.org/pdf/2602.01043]
updated: 2026-08-05
---

# A Deflationary Account of Quantum Theory

Barandes (2026, arXiv:2602.01043) is the programmatic statement of the **indivisible
interpretation** of quantum theory — the positive philosophical account that accompanies the
technical machinery in [[The Stochastic-Quantum Correspondence]] and
[[The Stochastic-Quantum Theorem]]. The central move is to identify the Hilbert-space formalism
as a **Markovian embedding** of an underlying indivisible stochastic process. This dissolves most
of the interpretational puzzles of quantum theory, and provides a principled first-principles
derivation of why complex numbers are necessary.

The paper is structured around a question: **why does quantum theory need the complex numbers?**
The answer falls out of the Markovian embedding picture: ℂ is the minimal algebraic structure
required to implement a unistochastic Markovian embedding of a general indivisible stochastic
process with N > 2 configurations.

---

## Markovian embeddings — the core technique

A **non-Markovian process** is one whose dynamical laws depend on more than the system's present
configuration — they depend on the history of past configurations. A **Markovian embedding** is
a change of mathematical representation that makes such a system *look* Markovian, by expanding
the state space with additional auxiliary variables.

The general recipe:

1. Start with a non-Markovian system with configuration space C.
2. Introduce an augmented "state space" S ⊃ C, whose elements encode enough history information
   to make the dynamics look first-order.
3. Write down a Markovian evolution law on S.
4. The original non-Markovian system is then a marginal or "shadow" of the Markovian system on S.

Markovian embeddings are not unique. Choosing different auxiliary state spaces or different
embedding maps gives different-looking Markovian formulations of the same underlying non-Markovian
dynamics.

**Signature features of a Markovian embedding** (as opposed to the genuine underlying process):

- **Murky ontology** — the expanded state space variables may have no direct physical meaning.
- **Large gauge freedom** — many different-looking representations give the same physical
  predictions (e.g., different choices of orthonormal basis, different unitaries).
- **Exotic mathematical structure** — complex numbers, Hilbert spaces, inner products arise as
  mathematical convenience, not physical necessity.

The paper argues that the standard Hilbert-space formalism is *precisely* a Markovian embedding of
this kind — and that recognising this dissolves the puzzles that follow from treating the
Hilbert-space ingredients as fundamental ontology.

---

## The Strocchi-Heslot formulation as a hint

A key motivating observation comes from the Strocchi-Heslot reformulation of quantum mechanics
(Strocchi 1966, Heslot 1985). See also [[Pilot-Wave Theories as Hidden Markov Models]].

Given a quantum system with N-dimensional Hilbert space and state vector |Ψ(t)⟩, decompose each
component into real and imaginary parts:

```
Ψᵢ(t) = (1/√2)(qᵢ(t) + ipᵢ(t))
```

The Schrödinger equation then becomes a system of **2N classical Hamiltonian equations of motion**
for the real variables (qᵢ, pᵢ):

```
q̇ᵢ = ∂H_SH/∂pᵢ
ṗᵢ = -∂H_SH/∂qᵢ
```

where the Strocchi-Heslot Hamiltonian H_SH is bilinear in (q, p) — a system of coupled harmonic
oscillators. The evolution is completely classical, deterministic, and Markovian in the
Strocchi-Heslot phase space.

**Key implication**: For an N-dimensional quantum system, the Strocchi-Heslot state space is
2N-dimensional and continuously infinite even for finite N. This is enormous relative to the
original discrete configuration space of N elements. If this is the Markovian embedding of some
underlying non-Markovian system, the underlying system must be **extremely non-Markovian** — far
more so than anything second-order.

Choosing a different orthonormal basis in Hilbert space = carrying out a linear canonical
transformation on the Strocchi-Heslot phase space. Time reversal: Ψᵢ(t) → KΨᵢ(-t), where K is
complex conjugation, reflecting the usual transformation law for state vectors.

---

## Complex numbers — the unique 2D normed division algebra

Section 2 grounds the role of complex numbers algebraically. By the Cayley-Dickson construction
and Hurwitz's theorem, there are exactly four normed division algebras: ℝ (dim 1), ℂ (dim 2),
ℍ quaternions (dim 4), and 𝕆 octonions (dim 8). The complex numbers ℂ are the unique
two-dimensional normed division algebra:

- Addition: (a,b) + (c,d) = (a+c, b+d)
- Multiplication: (a,b)(c,d) = (ac-bd, ad+bc)   ← not entry-wise!
- Conjugation: (a,b)* = (a,-b)
- Norm: |(a,b)| = √(a²+b²)

The non-entry-wise multiplication law is what gives ℂ its division property (and what makes it
non-trivial from the perspective of real-valued linear algebra).

**Pseudo-quaternions for time reversal**: To implement time-reversal transformations in the
Strocchi-Heslot picture, one needs the complex-conjugation operator K alongside the imaginary
unit i. The structure {1, i, iK} forms a set of pseudo-quaternions — broader than ℂ alone but
narrower than full quaternions ℍ. In a sense, quantum Hilbert spaces are defined over the
pseudo-quaternions, even though observables are typically constructed from ℂ only.

---

## Indivisible stochastic processes — axioms

An **indivisible stochastic process** is defined by (see also [[Barandes: Quantum Systems as
Indivisible Stochastic Processes]] and [[Temporal Divisibility]]):

**Fixed ingredients** (same for every run):
- A **configuration space** C with distinct configurations labeled i, j.
- **Transition maps** Γ(t ← t₀): C × C → [0,1] for pairs of target times t ∈ T and conditioning
  times t₀ ∈ T₀ ⊆ T — first-order conditional transition probabilities.

**Contingent ingredient** (varies between runs):
- A **standalone probability distribution** p(t): C → [0,1] at target times t ∈ T.

The law of total probability gives the **marginalization rule**:

```
pᵢ(t) = Σⱼ Γᵢⱼ(t ← t₀) pⱼ(t₀)
```

where Γ is a **column-stochastic matrix** (non-negative entries, columns summing to 1).

**Indivisibility**: not all target times are valid conditioning times. Even if Γ(t ← t₀) and
Γ(t′ ← t₀) exist for t > t′ > t₀, it may be that:

```
Γ(t ← t₀) ≠ Γ(t ← t′) Γ(t′ ← t₀)
```

for all stochastic Γ(t ← t′). This is the failure of the Chapman-Kolmogorov equation — the
defining property of indivisibility.

An indivisible stochastic process represents an **equivalence class** of non-Markovian stochastic
processes of arbitrary order that all agree on the sparse set of first-order conditional
probabilities Γ(t ← t₀). Each non-Markovian process in the class is called a
**non-Markovian realizer**. The indivisible process encodes only what is dynamically law-like,
abstracting away the specifics of any particular realizer's higher-order correlations.

---

## The stochastic-quantum correspondence

### Stochastic → Quantum direction

Given an indivisible stochastic process with N configurations and transition matrix Γ(t ← 0):

1. **Solve for a potential matrix**: Write Γᵢⱼ = |Θᵢⱼ|² for a (non-unique) complex-valued matrix
   Θ(t ← 0). The stochastic column-sum condition forces: Σᵢ |Θᵢⱼ|² = 1.

2. **If Γ is unistochastic**: Θ can be taken to be a **unitary matrix** U(t ← 0), the
   time-evolution operator. The system is a closed quantum system with Hilbert-space dimension N.

3. **If Γ is not unistochastic**: Define Kraus operators Kᵦ by taking one column of Θ at a time.
   They satisfy the Kraus identity Σᵦ Kᵦ†Kᵦ = 1. By **Stinespring dilation**, one can extend the
   N-dimensional system to an N'-dimensional system (N' ≤ N³) with a full unitary U(t ← 0).

4. **Initial probability → density matrix**: Encode pᵢ(0) as the diagonal of a density matrix
   ρ(0). Evolve as ρ(t) = U(t←0) ρ(0) U†(t←0). For rank-one ρ, write |Ψ(t)⟩ = U(t←0)|Ψ(0)⟩.

5. **Schrödinger equation**: If U(t←0) is smooth in t, define H(t) ≡ i ∂U/∂t · U† (Stone's
   theorem). Then i ∂|Ψ⟩/∂t = H|Ψ⟩ — the Schrödinger equation appears as a derived result.

### Quantum → Stochastic direction

Given a quantum system with N-dimensional Hilbert space and unitary U(t←0):

1. Choose a convenient orthonormal basis (same step used in path-integral formulation).
2. Define the transition matrix: **Γᵢⱼ(t ← 0) = |Uᵢⱼ(t ← 0)|²**.
3. This Γ is manifestly column-stochastic and unistochastic.
4. Phase information in U is erased — but this is harmless, because all empirical results come from
   measurement processes. Properly including measuring devices in the overall system, with basis
   vectors tracking pointer states, recovers the correct outcome probabilities via the Born rule.

The correspondence is **many-to-one in both directions**, much as the classical correspondence
between Newtonian, Lagrangian, and Hamiltonian mechanics is many-to-one.

---

## Why complex numbers are necessary

For N = 1 or N = 2, every doubly-stochastic matrix is orthostochastic (achievable by a real
orthogonal matrix). For **N > 2**, unistochastic matrices are strictly more general than
orthostochastic ones. A general transition matrix Γ with N > 2 requires a complex unitary U to
serve as its "square root" in the sense Γᵢⱼ = |Uᵢⱼ|². Real orthogonal matrices are insufficient.

Therefore, to implement the Markovian embedding of a generic indivisible stochastic process as a
Hilbert-space quantum system:

> **Complex numbers are necessary for N > 2.** They are not a mysterious axiom — they are
> the minimal algebraic structure that allows unitary (as opposed to merely orthogonal) matrices
> to serve as the "square root" of general stochastic transition matrices.

This gives a novel first-principles derivation of the role of ℂ in quantum theory — one that
grounds the complex numbers in the structure of stochastic matrices, not in any measurement
scenario or operational axiom.

---

## The indivisible interpretation

The paper names the resulting interpretation of quantum theory the **indivisible interpretation**
(or **indivisible quantum theory**):

| Feature                         | Standard QT (Hilbert-space)                       | Indivisible QT                                       |
|---------------------------------|---------------------------------------------------|------------------------------------------------------|
| Ontology                        | Wave functions / state vectors                    | Configurations in classical configuration space      |
| Wave functions                  | Fundamental                                       | Secondary derived mathematics (like the aether)      |
| Superposition                   | Literal (object in multiple configurations)       | No — probability distribution over actual configs    |
| Measurement problem             | Present                                           | Not present (no collapse postulate needed)           |
| Complex numbers                 | Axiomatic                                         | Derived from unistochastic structure                 |
| Non-Markovianity                | Hidden (dressed as unitary evolution)             | Explicit — the fundamental dynamical feature         |
| Causal locality                 | Unclear (apparent nonlocality via entanglement)   | Satisfied — see arXiv:2402.16935                     |

Wave functions are compared to:
- The **luminiferous aether** — a theoretical construct used to interpret wave mechanics, but not
  a physical object.
- **Magritte's pipe** (La trahison des images) — "Ceci n'est pas une pipe" — the image of a thing
  is not the thing itself.

Wave functions are not purely epistemic either. They encode a **blend of epistemic and nomological
information**, making them ill-classified by the Harrigan-Spekkens ψ-epistemic / ψ-ontic
framework.

In a sense, indivisible quantum theory is a **hidden-variables theory**, but an unusual one:
the "hidden variables" are the configurations themselves — the things actually seen in experiments.
They *replace* wave functions as the ontology, rather than augmenting them.

---

## Prospects for future research (as stated in the paper)

- Applications to dynamical systems and real-world stochastic models.
- Development of new algorithms for quantum systems.
- New ways of thinking about quantum causal models.
- Implications for statistical mechanics.
- Algebra-first formulations of quantum theory.
- Novel self-consistent generalisations of quantum theory starting from ISP axioms.
- Possible applications to quantum gravity.

---

## Relation to other wiki pages

| Page                                                    | Relation                                                                                |
|---------------------------------------------------------|-----------------------------------------------------------------------------------------|
| [[The Stochastic-Quantum Correspondence]]               | Technical companion — the full dictionary Γᵢⱼ = \|Uᵢⱼ\|²                              |
| [[The Stochastic-Quantum Theorem]]                      | Formal proof that every ISP embeds in a unistochastic process                           |
| [[Barandes: Quantum Systems as Indivisible Stochastic Processes]] | Full technical treatment of the ISP framework                                  |
| [[Pilot-Wave Theories as Hidden Markov Models]]         | HMM framing; pilot wave as latent variable of the same Markovian embedding              |
| [[Temporal Divisibility]]                               | Classical and quantum notions of divisibility; indivisibility defined                   |
| [[New Prospects for a Causally Local Formulation of QT]] | Shows indivisible QT satisfies causal locality                                         |

---

## Sources

- Barandes, J.A. (2026). "A Deflationary Account of Quantum Theory and its Implications for the
  Complex Numbers." arXiv:2602.01043. https://arxiv.org/pdf/2602.01043
- raw: wiki/raw/deflationary-account-qt.pdf
