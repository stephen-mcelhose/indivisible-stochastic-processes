---
title: "Barandes: Quantum Systems as Indivisible Stochastic Processes"
tags: [quantum, stochastic, divisibility, chapman-kolmogorov, foundations, indivisibility, bell-theorem, born-rule, bayesian-collapse]
sources: [https://arxiv.org/pdf/2507.21192]
updated: 2026-08-03
---

# Barandes: Quantum Systems as Indivisible Stochastic Processes

Jacob Barandes (Harvard, 2025) resolves the apparent incompatibility between
quantum mechanics and classical probability theory by identifying the single
hidden assumption responsible for it: **temporal divisibility**. Drop that
assumption and quantum evolution maps cleanly onto a classical Kolmogorov
stochastic process with strictly non-negative joint probability distributions.
All of quantum mechanics' distinctive phenomena — interference, superposition,
entanglement, apparent wave-function collapse — are shown to be mathematically
equivalent to the stochastic evolution being temporally indivisible.

## The core argument

### Classical stochastic processes and divisibility

A classical stochastic process assigns joint probabilities P(a, t₁; b, t₂; c, t₃; …)
to sequences of states. These probabilities are non-negative and normalise to 1 —
standard [[Kolmogorov Probability Theory|Kolmogorov axioms]].

From joint probabilities we derive transition probabilities:

```
T(b, t₂ | a, t₁) = P(b, t₂; a, t₁) / P(a, t₁)
```

A process is **temporally divisible** if, for any intermediate time t₂ between t₁ and t₃,
the transition matrix factorises through the intermediate states —
the [[Temporal Divisibility|Chapman-Kolmogorov equation]]:

```
T(c, t₃ | a, t₁) = Σ_b T(c, t₃ | b, t₂) · T(b, t₂ | a, t₁)
```

Classical Markov chains satisfy this by definition. **Divisibility is an assumption,
not a theorem of probability theory.** Kolmogorov's axioms impose non-negativity and
normalisation; they say nothing about factorisation through intermediate times.

### Quantum mechanics as an indivisible process

Choose a preferred basis (eigenstates of some observable) as the state space.
For a unitary propagator U(t_j, t_i) = exp(−iH(t_j − t_i)/ℏ), define joint
probabilities via the Born rule and quantum histories:

```
P(a, t₁; b, t₂; c, t₃) = | ⟨c|U(t₃,t₂)|b⟩ ⟨b|U(t₂,t₁)|a⟩ ψ(t₁) |²
```

These joint probabilities are strictly non-negative, properly normalised, and
satisfy all classical Kolmogorov axioms. But the two-step transition does not factorise:

```
T(c, t₃ | a, t₁) ≠ Σ_b T(c, t₃ | b, t₂) · T(b, t₂ | a, t₁)
```

Because U(t₃,t₁) = U(t₃,t₂)·U(t₂,t₁) is a coherent sum over intermediate states
*before* squaring, interference cross-terms appear. Forcing a classical factorisation
would require negative matrix entries — not a failure of probability, but a symptom
of demanding divisibility where none exists.

## Consequences

### Localising "quantum weirdness"

| Phenomenon | Account in this framework |
|---|---|
| Interference | Off-diagonal cross-terms from squaring a coherent amplitude sum; indivisibility prevents them factoring out |
| Superposition | System has definite state at every time; superposition lives in the amplitude, not the probability |
| Wave-function collapse | Standard Bayesian conditioning on new observations — no physical collapse dynamics required |
| Bell correlations | Bell's theorem implicitly assumes divisibility; indivisibility opens a local-realist loophole — see [[Bell's Theorem and Nonlocality]] |
| Negative quasiprobabilities | Artefacts of forcing a divisible structure onto an indivisible process; not intrinsic to quantum probability |

### Wave-function collapse as Bayesian updating

The projection postulate is recast as ordinary Bayesian conditioning. When a
measurement outcome is observed, probabilities update exactly as they would for
any classical observer receiving new information about a definite but previously
unknown state. No dynamical collapse mechanism is needed.

### Bell's theorem loophole

Bell's hidden-variable argument implicitly assumes temporal divisibility — that
joint probabilities over spacetime points factor appropriately. Indivisible processes
satisfy all of Bell's formal conditions while permitting a local-realist description.
This is a different loophole from superdeterminism or retrocausality; it arises
purely from dropping the divisibility axiom.

### Realist ontology

The framework is **ontically realist**: systems occupy definite actual states at all
times. No Copenhagen measurement-induced reality, no Bohmian pilot wave, no branching
multiverse. The price is temporal indivisibility — transitions are real, discontinuous
jumps that cannot be decomposed into intermediate fractional steps.

## Relation to other interpretations

| Framework | Stance on probability | Stance on definite states |
|---|---|---|
| Copenhagen | Epistemic/operationalist; no definite states outside measurement | No |
| Many-Worlds | Objective; branching restores divisibility | Yes (all branches) |
| Bohmian mechanics | Epistemic over hidden variables; deterministic underneath | Yes (pilot wave guides) |
| Consistent histories | Multiple incompatible frameworks allowed | Conditional |
| **Barandes (this paper)** | Classical Kolmogorov; non-negative everywhere | Yes, always |
| Wigner / quasiprobability | Restores divisibility at the cost of negative values | Framework-dependent |

See [[Quantum Interpretations]] for a fuller survey.

## Key points

- Temporal divisibility (Chapman-Kolmogorov factorisation) is an *assumption*, not a consequence of probability theory.
- Quantum mechanics admits strictly non-negative, Kolmogorov-valid joint distributions over its states.
- All quantum phenomena are mathematically equivalent to the stochastic evolution being temporally indivisible.
- Wave-function collapse reduces to Bayesian updating; no dynamical collapse is needed.
- Bell's theorem has a local-realist loophole through indivisibility.
- The framework is ontically realist: definite states at all times.

## Relation to earlier work

This 2025 paper is a synthesis and consolidation. The foundational technical paper is
[[The Stochastic-Quantum Correspondence]] (arXiv:2302.10778, 2023), which establishes the
dictionary Γᵢⱼ = |Uᵢⱼ|², the Stinespring dilation argument, division events, emergeables, and
the category problem in full detail. The formal theorem version is
[[The Stochastic-Quantum Theorem]] (arXiv:2309.03085).

## Sources

- https://arxiv.org/pdf/2507.21192 — Barandes, J.A. (2025). "Quantum Systems as Indivisible Stochastic Processes." arXiv:2507.21192.
