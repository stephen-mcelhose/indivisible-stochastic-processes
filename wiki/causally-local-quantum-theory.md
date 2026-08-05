---
title: "New Prospects for a Causally Local Formulation of Quantum Theory"
tags: [causal-locality, bell-theorem, nonlocality, unistochastic, reichenbach, bayesian-networks, directed-conditional-probabilities, entanglement, epr, hidden-variables, indivisibility, outcome-independence, parameter-independence, signal-locality]
sources: [https://arxiv.org/pdf/2402.16935]
updated: 2026-08-05
---

# New Prospects for a Causally Local Formulation of Quantum Theory

Barandes (2024, arXiv:2402.16935) argues that by stepping outside the wave-function paradigm and
reformulating quantum theory as a theory of **unistochastic processes**, one can introduce a new
principle of causal locality — one that avoids the problems in Bell's principle of local causality —
and show directly that quantum theory satisfies it. The result is a hidden-variables interpretation
that is (arguably) **causally local**.

This paper applies the unistochastic framework from
[[The Stochastic-Quantum Correspondence]] (arXiv:2302.10778) and
[[The Stochastic-Quantum Theorem]] (arXiv:2309.03085) to the question of locality and causation,
a direction that was flagged as future work in those papers. See also [[Bell's Theorem and Nonlocality]]
for the standard Bell framework this paper is responding to.

## Taxonomy of locality notions

The paper begins with a careful survey of distinct locality concepts that are often conflated:

- **Signal locality**: A theory is signal-local if it does not permit faster-than-light transmission
  of controllable signals. The **no-communication theorem** establishes that standard quantum theory
  is signal-local.
- **Action at a distance**: Force laws (like Newtonian gravity) that instantaneously couple distant
  bodies. Newtonian mechanics is action-at-a-distance and presumably signal-nonlocal.
- **Cluster decomposition principle**: Correlation functions for widely separated systems decompose
  into products of local correlation functions. Standard in quantum field theory.
- **Einstein separability**: Physical states of distant systems are independent. Violated by
  entanglement in the wave-function formalism.
- **Bell's local causality**: See below — a specific mathematical factorisation condition involving
  hidden variables.

These are logically distinct. A theory can be signal-local without satisfying Bell's local causality,
and a theory can violate Bell's local causality without admitting superluminal signalling.

## Bell's principle of local causality and its problems

Bell's principle of local causality (1981) states that conditioning on variables λ representing
beables localised in the overlap of the past light cones of two measurement outcomes A and B should
screen off each outcome from the other:

```
ρ(A|a, b, λ, B) = ρ(A|a, λ)
ρ(B|a, b, λ) = ρ(B|b, λ)
```

This is equivalent (jointly) to the **factorisation condition**:

```
ρ(A, B|a, b, λ) = ρ(A|a, λ) · ρ(B|b, λ)        (Bell local causality)
```

Bell himself was uneasy about this second formulation:

> "The above principle of local causality is not yet sufficiently sharp and clean for mathematics…
> So the next step should be viewed with the utmost suspicion."
> — Bell, 1990 lecture "La Nouvelle Cuisine"

The factorisation condition decomposes into two independently stated assumptions:

- **Outcome Independence**: ρ(A, B|a, b, λ) = ρ(A|a, b, λ) · ρ(B|a, b, λ)
- **Parameter Independence**: ρ(A|a, b, λ) = ρ(A|a, λ) and ρ(B|a, b, λ) = ρ(B|b, λ)

Quantum theory satisfies Parameter Independence but violates Outcome Independence. Bell's theorem
proves that all theories empirically equivalent to quantum mechanics must violate Bell's local
causality (i.e., the factorisation condition fails for some experimental statistics).

## Reichenbach's principle — the hidden assumption

Bell's principle of local causality implicitly invokes **Reichenbach's principle of common causes**:
if two variables A and B are correlated but do not causally influence each other, there must exist
some other variable C such that conditioning on C renders them independent:

```
P(A, B|C) = P(A|C) · P(B|C)
```

The role of Reichenbach's "common cause" variable C is played by the hidden variable λ in Bell's
factorisation. The crucial point: Reichenbach's principle requires the common cause to be a
**variable that can be conditioned on and summed or integrated over**.

This assumption is reasonable in classical physics but is not mandatory. As William Unruh observed:

> "Those correlations do not require some mysterious non-local action to be explained.
> They are simply there, as are correlations in a classical system, due to the evolution from a
> common (quantum) cause in the past."

An indivisible stochastic theory might have common-cause local interactions without those
interactions being expressible as a conditionable variable in the theory's microphysical
conditional probabilities. Reichenbach's principle would then fail — not because of non-locality
but because the theory does not supply intermediate joint probability distributions.

Other bell-type theorems (e.g., Wigner's Friend extensions) similarly assume joint probability
distributions for subsystems at intermediate times in an overall unitary process; the unistochastic
formulation provides principled reasons why such distributions should not be assumed to exist.

## The unistochastic formulation — review

The paper reviews the unistochastic reformulation of quantum theory (see
[[The Stochastic-Quantum Correspondence]] for full detail):

- **Configuration space** C = {1, …, N}.
- **Transition matrix** Γᵢⱼ(t) = p(i, t | j, 0) — directed conditional probabilities.
- **Unistochastic**: Γᵢⱼ(t) = |Uᵢⱼ(t)|² for a unitary U(t).
- **Interference** = the discrepancy Γ(t) ≠ Γ(t ← t′) · Γ(t′), arising because modulus-squaring
  does not commute with matrix multiplication.
- **Density matrix**: ρ(t) = U(t) ρ(0) U†(t), with pᵢ(t) = tr(Pᵢ ρ(t)).
- **Hamiltonian / Schrödinger equation** emerge from the unistochastic structure.

The key point for causality: the microphysical laws are **directed conditional probabilities**
Γᵢⱼ(t) — the future configuration is conditioned on the past. This is the causal arrow built into
the formalism. Unlike deterministic theories where p(b|a) = p(a|b) = 1 (causal asymmetry is lost),
stochastic processes have genuinely directional conditional probabilities.

## Directed conditional probabilities as causal structure: Bayesian networks

Bayesian networks provide a framework for encoding causal relationships via directed conditional
probabilities. In a Bayesian network, a basic law takes the form p(a|b, c, d): the value a of
random variable A is conditioned on the values of B, C, D. This encodes that B, C, D causally
influence A.

A **key distinction**: the basic (nomological) directed conditional probability p(a|b,c,d) differs
from the derived (contingent) conditional probability p(b|a,c,d), which can be obtained by
Bayes' theorem but depends on the contingent joint probability p(b,c,d). The basic directed
probabilities are the laws; derived ones are contingencies.

In a deterministic reversible theory, p(b|a) = p(a|b) = 1, so the directed asymmetry is lost.
Stochastic theories preserve it. This is why directed conditional probabilities are natural carriers
of causal information.

The unistochastic transition probabilities Γᵢⱼ(t) = p(i, t | j, 0) are exactly Bayesian-network-style
directed conditional probabilities — future configuration i is conditioned on past configuration j.
They encode causal influences from past to future configurations.

## A microphysical notion of causal independence

For a composite unistochastic system with two subsystems Q and R (so i = (qₜ, rₜ) and
j = (q₀, r₀)), **Q is free of causal influence from R** over the interval [0, t] iff:

```
p(qₜ, t | (q₀, r₀), 0) = p(qₜ, t | q₀, 0)       (eq. 54)
```

That is, after marginalising over R's final configuration rₜ, the conditional probability for Q's
configuration at t should not depend on R's initial configuration r₀.

## The improved principle of causal locality

The paper's central contribution (eq. 55):

> **A theory with microphysical directed conditional probabilities is causally local if any pair
> of localized systems Q and R that remain at spacelike separation for the duration of a given
> physical process do not exert causal influences on each other, in the sense that the directed
> conditional probabilities for Q are independent of R, and vice versa.**

This is simpler and more transparent than Bell's principle:
- It does not invoke Reichenbach's principle of common causes.
- It does not require the existence of a conditionable hidden variable λ.
- It is phrased directly in terms of the microphysical directed conditional probabilities of the
  theory (the Γᵢⱼ(t)).
- It does not assume an interventionist conception of causation.

## Quantum theory satisfies the improved criterion

**Proof (spacelike-separated case):** For two subsystems Q and R that remain at spacelike
separation during the process, standard quantum field theory implies the unitary time-evolution
operator tensor-factorises:

```
UQR(t) = UQ(t) ⊗ UR(t)       (eq. 56)
```

Because modulus-squaring commutes with tensor products (unlike with matrix multiplication), the
transition matrix also tensor-factorises:

```
ΓQR(t) = ΓQ(t) ⊗ ΓR(t)       (eq. 57)
```

From the definition of transition probabilities:

```
p((qₜ, rₜ), t | (q₀, r₀), 0) = p(qₜ, t | q₀, 0) · p(rₜ, t | r₀, 0)       (eq. 58)
```

Marginalising over rₜ gives p(qₜ, t | (q₀, r₀), 0) = p(qₜ, t | q₀, 0) — independent of r₀. By
symmetry, the reverse holds too. Hence **spacelike-separated systems do not causally influence each
other** under the improved criterion. QED.

## Entanglement is causal influence from a local interaction — not non-locality

**Interacting case:** If Q and R locally interact at time t′, then UQR(t′) fails to
tensor-factorize:

```
UQR(t′) ≠ UQ(t′) ⊗ UR(t′)       (eq. 59)
```

Because ΓQR(t) encodes cumulative statistical information from time 0, the transition matrix
continues to fail to tensor-factorize for all t ≥ t′ (at least until the next division event):

```
ΓQR(t) ≠ ΓQ(t) ⊗ ΓR(t)       for t ≥ t′    (eq. 60)
```

This failure of tensor-factorisation **is entanglement** at the stochastic level. The factorisation
(eq. 58) also breaks down, so Q and R do exert causal influences on each other — stemming from
their **local interaction at t′**.

The common cause is the local interaction at t′. But that interaction is not a "variable" that can
be plugged into the microphysical directed conditional probabilities. Hence Reichenbach's principle
does not hold — not because of non-locality but because indivisible stochastic theories do not
supply the required intermediate joint distributions.

## EPR revisited: no causal influence between Alice and Bob

Consider Alice (observer A) with access to subsystem Q and Bob (observer B) with access to
subsystem R, with A and B remaining spacelike separated. The joint system QRAB has a transition
matrix with directed conditional probabilities:

```
p((qₜ, rₜ, aₜ, bₜ), t | (q₀, r₀, a₀, b₀), 0)
```

The paper shows (via a calculation closely related to the no-communication theorem) that after
marginalising over qₜ, rₜ, and bₜ:

```
p(aₜ, t | (q₀, r₀, a₀, b₀), 0) = p(aₜ, t | (q₀, r₀, a₀), 0)       (eq. 71)
```

The conditional probability for Alice's outcome aₜ is **independent of Bob's initial configuration
b₀**. Hence B does not causally influence A under the improved criterion. By symmetry, A does not
causally influence B.

The key step: after the Q-R interaction at t′, the relative evolution UQRAB(t ← t′)
tensor-factorises as UQA(t ← t′) ⊗ URB(t ← t′) (Q-A interact locally; R-B interact locally; no
Q-A/R-B cross-interactions after t′). The marginalised probability for A therefore depends only on
(q₀, r₀, a₀) and not on b₀.

## Why the wave-function paradigm makes causal locality hard

The paper observes that in wave-function formulations:
- **Copenhagen / instrumentalist QM**: Only measurement outcomes have meaning; no microphysical
  causal structure exists between measurements.
- **Many-Worlds**: The wave function branches; it is unclear how to identify "causal influences"
  in a branching universe without reference to abstract agents.
- **Bohmian mechanics**: The guiding equation explicitly requires a preferred foliation of
  spacetime; Lorentz invariance is violated at the microphysical level.
- **Stochastic collapse (GRW)**: Collapse events are specified in terms of the wave function, not
  configurations; causal structure is unclear.

None of these provide a hospitable domain for causal talk beyond interventionism. The unistochastic
formulation is different: the microphysical directed conditional probabilities naturally encode
causal relationships (Q causes R iff Γ does not factorise), and the theory is free of wave
functions as primary ontological ingredients.

## Indivisibility and the absence of intermediate joint distributions

A crucial consequence of indivisibility: the unistochastic theory does not supply joint probability
distributions p(iₜ′, iₜ) for intermediate times t′ ∉ T₀ (conditioning times). This is not a
deficiency — it is by design. The theory's laws are directed conditional probabilities from a
conditioning time to a target time; they do not provide intermediate joint distributions.

This is precisely why the Reichenbach common-cause requirement fails: the local interaction at t′
is a real physical event, but it is not a random variable that one can condition on and sum over
within the theory's framework. The indivisible stochastic laws simply do not provide that structure.

Contrast this with assumptions embedded in some extended Bell-type theorems (like Wigner's Friend
variants) that presuppose the existence of theoretical joint probability distributions at
intermediate times during unitary evolution. The unistochastic formulation denies their existence.

## Summary of the causal locality argument

| Step                          | Result                                                                                     |
|-------------------------------|--------------------------------------------------------------------------------------------|
| Reformulate QT                | Every quantum system = unistochastic process with directed conditional probs Γᵢⱼ(t)       |
| Define causal influence        | R causally influences Q iff Γ(t) fails to factor: p(qt \| q0, r0) ≠ p(qt \| q0)          |
| Improved causal locality        | A theory is causally local if spacelike-separated systems do not causally influence each other |
| QT proof (spacelike)           | UQR = UQ ⊗ UR → ΓQR = ΓQ ⊗ ΓR → conditional probs factor → no causal influence           |
| Entanglement (interacting case)| Local interaction at t′ → Γ fails to factor → Q and R causally influence each other       |
| EPR / Alice-Bob               | After marginalisation, p(at \| q0,r0,a0,b0) = p(at \| q0,r0,a0) — B doesn't influence A  |
| Bell's theorem evaded          | Bell's principle of local causality implicitly assumes Reichenbach; unistochastic theory violates Reichenbach without non-locality |

## Key points

- Bell's principle of local causality implicitly depends on Reichenbach's principle of common
  causes — requiring the existence of a conditionable variable screening off correlations. Bell
  himself said the mathematical implementation "should be viewed with the utmost suspicion."
- Quantum theory, reformulated as a unistochastic theory, violates Reichenbach's principle but
  not because of non-locality: the local interaction is the common cause, but it is not a variable
  in the theory's laws.
- The improved principle of causal locality (eq. 55): spacelike-separated systems do not causally
  influence each other if their directed conditional probabilities are independent.
- UQR(t) = UQ(t) ⊗ UR(t) for spacelike-separated Q, R → ΓQR = ΓQ ⊗ ΓR → causal independence.
- Entanglement = causal influence from a past local interaction, not instantaneous non-local action.
- EPR: Alice and Bob are causally independent; the marginal probability for Alice is independent of
  Bob's initial configuration. This follows from the no-communication theorem structure.
- Directed conditional probabilities are natural carriers of causal information; deterministic
  theories lose this asymmetry.
- The unistochastic formulation may provide "a general hidden-variables interpretation of quantum
  theory that is arguably compatible with causal locality."

## Sources

- Barandes, J.A. (2024). "New Prospects for a Causally Local Formulation of Quantum Theory." arXiv:2402.16935. https://arxiv.org/pdf/2402.16935
- raw: wiki/raw/causally-local-quantum-theory.pdf
