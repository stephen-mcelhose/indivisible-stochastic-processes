---
title: Kolmogorov Probability Theory
tags: [probability, foundations, kolmogorov, axioms, joint-distributions, conditional-probability, interpretations]
sources: [https://plato.stanford.edu/entries/probability-interpret/, https://arxiv.org/pdf/2507.21192]
updated: 2026-08-03
---

# Kolmogorov Probability Theory

Andrei Kolmogorov's 1933 axiomatisation (*Grundbegriffe der Wahrscheinlichkeitsrechnung*) is
the standard mathematical foundation for probability. A probability space is a triple (Ω, ℱ, P)
where Ω is a sample space, ℱ is a sigma-algebra of events, and P is a measure satisfying three axioms:

1. **Non-negativity**: P(A) ≥ 0 for all A ∈ ℱ
2. **Normalisation**: P(Ω) = 1
3. **Countable additivity**: P(⋃ Aᵢ) = Σ P(Aᵢ) for pairwise disjoint events

## What the axioms say — and don't say

The axioms impose non-negativity, normalisation, and additivity. They say nothing about:

- How probabilities evolve over time
- Whether transition probabilities must factorise through intermediate states
- Any requirement of [[Temporal Divisibility]]

This is the key observation in [[Barandes: Quantum Systems as Indivisible Stochastic Processes]]:
the apparent conflict between quantum mechanics and classical probability is **not** a failure of
Kolmogorov's framework. Quantum systems admit strictly non-negative, normalised joint probability
distributions that satisfy all three axioms. The conflict arises from an extra assumption —
temporal divisibility — that Kolmogorov never required.

## Conditional probability and joint distributions

Conditional probability is derived from the joint:

```
P(B | A) = P(A ∩ B) / P(A)     (provided P(A) > 0)
```

For sequences of events at times t₁ < t₂ < t₃, the joint probability
P(a, t₁; b, t₂; c, t₃) is non-negative and normalises to 1. The transition probability
is just conditional probability:

```
T(b, t₂ | a, t₁) = P(b, t₂; a, t₁) / P(a, t₁)
```

Classical stochastic processes add the Markov property and the [[Temporal Divisibility|Chapman-Kolmogorov equation]]
on top of this — but those are additional structural assumptions, not axioms.

## Countable additivity: a subtle point

Kolmogorov himself viewed infinite probability spaces as idealisations. Countable additivity
(vs. mere finite additivity) is not universally accepted — de Finetti and others work with
finitely additive probability. The distinction matters for some limit arguments but not for
the finite-state processes central to [[Temporal Divisibility]] or quantum stochastic processes.

## Interpretations of probability

The Kolmogorov axioms are a *mathematical* framework — they don't say what probability *means*.
Several interpretations are consistent with them (Hájek, SEP 2023):

| Interpretation | What probability is | Key proponent |
|---|---|---|
| Classical (Laplace) | Ratio of favourable to equally possible outcomes | Laplace |
| Frequentist | Limiting relative frequency in an infinite sequence | von Mises, Reichenbach |
| Propensity | Physical tendency of a setup to produce an outcome | Popper |
| Subjective (Bayesian) | Rational agent's degree of belief | de Finetti, Savage, Ramsey |
| Best-system | Chance as part of the simplest-strongest-fitting theory of the world | Lewis |

The Barandes framework uses probability in the frequentist/objective sense: joint probabilities
are empirically defined frequencies over an ensemble of runs. Wave-function "collapse" then
becomes Bayesian updating — shifting between these interpretations within the same formal framework.
The choice of probability interpretation tracks directly onto the choice of quantum interpretation:
Bayesian probability → QBism or Copenhagen; frequentist/objective → Barandes or Bohmian. See
[[Quantum Interpretations]].

## Quasiprobabilities and why they are not Kolmogorov probabilities

Frameworks like the Wigner function assign negative values to regions of phase space.
These violate non-negativity axiom 1 — they are **not** Kolmogorov probabilities. They arise
when one insists on a divisible (Markov) structure on a system whose true dynamics are indivisible.
Dropping divisibility recovers genuine non-negative probabilities without modifying the axioms.
See [[Temporal Divisibility]].

## Key points

- Kolmogorov (1933): non-negativity, normalisation, countable additivity — nothing more.
- Temporal divisibility is an additional assumption, not part of the axioms.
- Quantum mechanics is Kolmogorov-compatible once divisibility is dropped.
- Multiple interpretations (frequentist, Bayesian, propensity) are consistent with the same axioms.
- Negative quasiprobabilities signal forced divisibility, not a failure of probability theory.

## Sources

- Hájek, A. "Interpretations of Probability." *Stanford Encyclopedia of Philosophy* (2023). https://plato.stanford.edu/entries/probability-interpret/
- Kolmogorov, A.N. *Grundbegriffe der Wahrscheinlichkeitsrechnung* (1933). English translation: *Foundations of the Theory of Probability*, Chelsea (1956).
- Barandes, J.A. (2025). "Quantum Systems as Indivisible Stochastic Processes." arXiv:2507.21192. https://arxiv.org/pdf/2507.21192
