---
title: "Bell's Theorem and Nonlocality"
tags: [bell-theorem, nonlocality, hidden-variables, CHSH, loopholes, entanglement, quantum-foundations, indivisibility, local-realism]
sources: [https://arxiv.org/pdf/1303.2849]
updated: 2026-08-03
---

# Bell's Theorem and Nonlocality

Bell's theorem (1964) proves that no theory of **local hidden variables** (LHV) can reproduce
all predictions of quantum mechanics. The theorem transformed the EPR debate from philosophy into
a testable empirical question: correlations between entangled particles violate inequalities that
any local-realistic theory must satisfy. Brunner, Cavalcanti, Pironio, Scarani, and Wehner (2014)
provide the canonical modern review, recasting Bell nonlocality as an operational resource with
applications in device-independent quantum information.

Crucially for this wiki, Barandes (2025) identifies an additional hidden assumption in Bell's
argument — temporal divisibility — that opens a local-realist loophole distinct from all the
standard ones. See [[Barandes: Quantum Systems as Indivisible Stochastic Processes]] and the
dedicated section below.

## The Bell scenario

Two space-like separated observers, **Alice** and **Bob**, each receive one particle from a shared
source. Alice chooses a measurement setting x ∈ {0,1} and records outcome a; Bob chooses y ∈ {0,1}
and records outcome b. The experiment's statistics are the **behavior** P(a, b | x, y) — the joint
conditional distribution over outcomes given settings.

### Local hidden variable models

A behavior P(a, b | x, y) admits an **LHV representation** if there exists a probability space Λ
of hidden variables λ such that:

```
P(a, b | x, y) = ∫_Λ p(λ | x, y) P(a | x, λ) P(b | y, λ) dλ
```

where the outcome factorises: Alice's result depends only on her setting and the hidden variable,
and Bob's only on his. This is the mathematical expression of **local causality**.

Three assumptions are built into this structure:

| Assumption       | Content                                                                               | What fails if violated               |
|------------------|---------------------------------------------------------------------------------------|--------------------------------------|
| Locality         | a is independent of y (and b of x) given λ                                           | Faster-than-light signalling allowed |
| Realism          | λ encodes pre-existing values that determine outcomes                                 | Outcomes have no prior reality       |
| Independence     | p(λ \| x, y) = p(λ) — settings are uncorrelated with hidden variables                | Freedom-of-choice / superdeterminism |

Bell's theorem states that the set of LHV-achievable behaviors is a **strict subset** of quantum-
mechanically achievable behaviors: there exist quantum states and measurements that violate
inequalities satisfied by every LHV model.

## The CHSH inequality

The Clauser-Horne-Shimony-Holt (CHSH) inequality is the canonical bipartite Bell inequality.
For outcomes a, b ∈ {−1, +1} and settings x, y ∈ {0, 1}, define correlation functions:

```
E(x, y) = ⟨ab⟩_{xy} = Σ_{a,b} ab · P(a, b | x, y)
```

The CHSH combination is:

```
S = E(0,0) + E(0,1) + E(1,0) − E(1,1)
```

**LHV bound:** Every LHV model must satisfy |S| ≤ 2. This follows purely from
[[Kolmogorov Probability Theory|classical probability]] and the three assumptions above.

**Quantum violation:** Quantum mechanics permits |S| up to Tsirelson's bound:

```
S_quantum ≤ 2√2 ≈ 2.828
```

achieved by measuring a maximally entangled two-qubit state (Bell state) in appropriately
chosen bases. The algebraic maximum (if no constraints applied) would be 4; the no-signaling
principle alone constrains correlations but does not recover the Tsirelson bound.

### The three-set hierarchy

Physical correlations form nested convex sets:

```
Local polytope L ⊊ Quantum set Q ⊊ No-signaling set NS
```

- **L (local polytope):** Convex polytope; vertices are deterministic LHV strategies; facets are
  tight Bell inequalities (CHSH, etc.). Everything inside is classically explainable.
- **Q (quantum set):** Convex but *not* a polytope (boundary is smooth, not faceted). Strictly
  contains L — quantum mechanics is nonlocal. Bounded by the Tsirelson hierarchy.
- **NS (no-signaling polytope):** All correlations consistent with relativistic no-signaling.
  Contains Q; its extreme points beyond Q include PR boxes that reach S = 4 but cannot be
  physically realised by any quantum state.

## Beyond CHSH: other Bell inequalities

**CGLMP inequalities** generalise CHSH to d-outcome (high-dimensional) systems; maximal violation
uses non-maximally entangled states, illustrating that maximal entanglement ≠ maximal nonlocality.

**Mermin-Klyshko inequalities** scale to n-qubit multipartite settings. The n-qubit GHZ state
violates the Mermin inequality by a factor exponential in n — quantum nonlocality grows with
system size.

**Svetlichny inequalities** distinguish genuine multipartite nonlocality (no bipartition is local)
from mere biseparable nonlocality.

## Loopholes

Every experimental test of Bell inequalities must make auxiliary assumptions. Violations of those
assumptions are **loopholes** — ways a local model could fake apparent nonlocality.

### Detection (fair-sampling) loophole

Real detectors have finite efficiency η < 1. If the detected subset is not representative of all
emitted pairs, a local model can exploit "no-click" events to fake violations.

**Critical efficiency** for symmetric CHSH with maximally entangled states:

```
η_crit = 2 / (1 + √2) ≈ 82.8%
```

Eberhard (1993) showed that non-maximally entangled states lower this to η_crit → 2/3 ≈ 66.7%
in asymmetric setups. Closing this loophole requires very high-efficiency detectors (transition-
edge sensors, superconducting nanowires, trapped ions).

### Locality loophole

If Alice's setting choice can signal to Bob's detector (or vice versa) via a subluminal or luminal
signal, locality fails. Closing it requires that Alice's setting-and-outcome event is **spacelike
separated** from Bob's setting-and-outcome event. Aspect's 1982 experiment first addressed this
with dynamically switched polarisers, but used periodic (not random) switching — a residual concern.

### Freedom-of-choice (measurement independence) loophole

Bell's independence assumption p(λ | x, y) = p(λ) can fail if the settings and the hidden
variables share a common past cause. Extreme violations give **superdeterminism**: every event,
including experimenters' choices, was pre-correlated at the Big Bang. Superdeterminism is
technically a local-realist account but abandons the possibility of controlled experimentation.

Partial violations are quantifiable: even allowing 1/15 correlation between settings and λ is
sufficient to explain all current Bell violations (Hall 2010). Cosmic photon experiments (the
"Big Bell Test", 2018) and rando-number-generator diversity push this loophole to very high
statistical cost.

### Retrocausality

Future setting choices causally influence past hidden variable values. Local in the spatial sense,
but requires abandoning the forward-directed arrow of time. Not widely accepted as satisfactory
but logically consistent with relativity under time-symmetric interpretations.

### Memory loophole

Standard Bell proofs assume trials are i.i.d. (independent, identically distributed). Devices
with internal memory can adapt strategy across a run. Resolved by rigorous statistical analysis
using Martingale theory (Gill bound) — no physical change to the experiment needed.

### Coincidence-time loophole

In photon experiments, events are paired by a coincidence window Δt. If detection timing depends
on settings, local models can game which pairs fall inside the window. Closed by fixed time-bin
clocking where non-detections are explicitly counted as null outcomes.

### The indivisibility loophole (Barandes)

This is a loophole **not discussed** in Brunner et al. (2014), identified by Barandes (2025).

Bell's hidden-variable argument implicitly assumes **temporal divisibility** — that joint
probabilities over spacetime measurement events factorise through intermediate times in the
[[Temporal Divisibility|Chapman-Kolmogorov sense]]:

```
P(a, t_A; b, t_B) = Σ_λ P(a | x, λ) · P(b | y, λ) · P(λ)
```

This factorisation *is itself* the divisibility condition applied across the measurement events.
An indivisible stochastic process (see [[Temporal Divisibility]]) can satisfy all of Bell's formal
locality and realism conditions while yielding correlations that violate Bell inequalities, because
the joint probability cannot be decomposed into independent factors through intermediate times.

Crucially:
- The indivisibility loophole is **not superdeterminism**: it doesn't require a past common cause
  correlating settings with hidden variables.
- It is **not retrocausality**: it doesn't require future settings to influence past states.
- It is **not a detection artifact**: it applies even with perfect detectors.
- It arises purely from dropping the divisibility axiom — which [[Kolmogorov Probability Theory]]
  never required.

In the Barandes framework, quantum mechanics *is* a local, realist, Kolmogorov-valid stochastic
process — but an indivisible one. Bell-violating correlations are exactly what an indivisible
process produces when one naively applies the divisibility-assuming LHV factorisation.

See [[Barandes: Quantum Systems as Indivisible Stochastic Processes]] for the full construction.

## Loophole-free Bell tests

All major loopholes were closed simultaneously for the first time in 2015 by three independent
groups (Delft/Hensen et al., Vienna/Giustina et al., NIST/Shalm et al.) using different physical
systems (NV centres in diamond, photons with high-efficiency detectors). Key requirements:

1. Detection efficiency above the critical threshold (superconducting nanowires, transition-edge sensors)
2. Spacelike separation of setting choices and outcomes
3. Fast, unpredictable (quantum or cosmic) random-number generators for settings
4. Fixed time-bin clocking to eliminate coincidence loophole

These experiments definitively rule out LHV models that satisfy locality, realism, and independence
— subject to the residual loopholes (superdeterminism, retrocausality, indivisibility) that no
experiment can close by its design.

## Applications: device-independent quantum information

Bell nonlocality is an operational resource. Correlations that violate Bell inequalities enable:

**Device-independent QKD (DI-QKD):** The security of a quantum key distribution protocol can be
certified without trusting the devices used. If Alice and Bob observe a Bell violation, an
eavesdropper holding the devices cannot have pre-programmed the outcomes — the randomness is
certified by the violation itself.

**Randomness expansion/generation:** A short certified-random seed fed into a Bell-violating device
can be expanded into a longer random string, with security guaranteed by the Bell violation
regardless of the device's internal workings.

**Self-testing:** Certain maximal quantum violations (e.g., S = 2√2 for CHSH) certify the
underlying state and measurements up to local unitaries — a uniquely quantum form of device
characterisation from statistics alone.

**Device-independent entanglement witnesses:** Bell violation implies entanglement; the magnitude
quantifies it in a device-independent way.

## Key points

- Bell's theorem: no LHV theory (local, realist, independent settings) can match all quantum predictions.
- CHSH inequality: LHV bound |S| ≤ 2; quantum bound S ≤ 2√2 (Tsirelson); no-signaling allows up to 4.
- The geometry: local polytope ⊊ quantum set ⊊ no-signaling polytope.
- Standard loopholes: detection, locality, freedom-of-choice, retrocausality, memory, coincidence-time.
- The **indivisibility loophole** (Barandes 2025): Bell's LHV factorisation assumes temporal
  divisibility; dropping it gives a local-realist account without any of the above loophole costs.
- Loophole-free tests (2015) conclusively close all standard loopholes, but the indivisibility
  loophole is conceptually orthogonal to experimental design.
- Bell nonlocality is a device-independent resource enabling DI-QKD, randomness certification,
  and self-testing.

## On the indivisibility loophole and Bell's completeness requirement

[[Norsen: Local Causality and Completeness — Bell vs. Jarrett]] (arXiv:0808.2178) sharpens
the question. Norsen establishes that Bell's local causality requires a *complete*
specification λ of the shielding region — not merely a Markovian state. This bears directly
on the indivisibility loophole: the loophole's force depends on whether an indivisible
process admits any complete historical λ that factors the joint Alice-Bob correlations.
If such a λ exists (even defined over the full history), Norsen's argument would close the
loophole. If no such λ exists because indivisibility is irreducible, the loophole is genuine.
This is the precise question for experiment [[W03 — Bell Loophole]].

## Sources

- Brunner, N., Cavalcanti, D., Pironio, S., Scarani, V., Wehner, S. (2014). "Bell nonlocality." *Rev. Mod. Phys.* 86, 419. arXiv:1303.2849. https://arxiv.org/pdf/1303.2849
- Barandes, J.A. (2025). "Quantum Systems as Indivisible Stochastic Processes." arXiv:2507.21192. https://arxiv.org/pdf/2507.21192
- Barandes, J.A. (2024). "New Prospects for a Causally Local Formulation of Quantum Theory." arXiv:2402.16935. https://arxiv.org/pdf/2402.16935 — introduces the improved causal-locality principle and shows unistochastic QT satisfies it. See [[New Prospects for a Causally Local Formulation of Quantum Theory]].
- Barandes, J.A., Hasan, M., Kagan, D. (2025). "The CHSH Game, Tsirelson's Bound, and Causal Locality." arXiv:2512.18105. https://arxiv.org/pdf/2512.18105 — novel proof of Tsirelson's bound from causal locality postulate; PR boxes ruled out. See [[The CHSH Game, Tsirelson's Bound, and Causal Locality]].
