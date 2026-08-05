---
title: "Pilot-Wave Theories as Hidden Markov Models"
tags: [pilot-wave, bohmian-mechanics, hidden-markov-model, latent-variables, wave-function-realism, ontology, non-markovian, foldy-wouthuysen, gauge-invariance, strocchi-heslot, quantum-interpretations, de-broglie-bohm, interference, configuration-space]
sources: [https://arxiv.org/pdf/2602.10569]
updated: 2026-08-05
---

# Pilot-Wave Theories as Hidden Markov Models

Barandes (2026, arXiv:2602.10569) argues that the de Broglie-Bohm pilot wave is best understood
as a collection of **latent variables in a hidden Markov model** — and that neither the ontological
view (pilot wave as physical reality) nor the nomological view (pilot wave as law of nature) is
tenable. The paper builds this case through three independent lines of argument: the formal
resemblance to HMM latent variables, Foldy-Wouthuysen gauge freedom, and canonical ambiguity in
the wave function's own phase space (Strocchi-Heslot phase space).

This paper sits within Barandes' broader programme. From the indivisible stochastic process
perspective, wave functions are latent variables that make non-Markovian stochastic processes look
Markovian. See [[Barandes: Quantum Systems as Indivisible Stochastic Processes]],
[[The Stochastic-Quantum Correspondence]], and [[Quantum Interpretations]].

---

## Six views of the quantum state

Contemporary postures on the quantum state:

1. **(Statistical)** QS = statement about statistical distributions of measurement outcomes
   (orthodox/textbook).
2. **(Epistemic-over-measurements)** QS = observer knowledge about measurement results
   (Copenhagen, QBism).
3. **(Epistemic-over-ontology)** QS = observer knowledge about ontological entities (ψ-epistemic;
   conflicts with PBR theorem).
4. **(Ontological-monistic)** QS = sole ontology of the universe (Many Worlds; faces FW
   gauge problem — state vectors are not gauge invariant).
5. **(Ontological-pluralistic)** QS is part of physical reality alongside particles (de Broglie-Bohm,
   some GRW approaches).
6. **(Nomological)** QS is a feature of dynamical laws (Dürr-Goldstein-Zanghì; awkward because
   quantum states have contingent initial conditions, complex time-dependence, and non-trivial
   time-reversal behaviour).

**Proposed view 7 — (Latent-variable):** the quantum state is a latent variable in a hidden
Markov model; the physically real underlying processes are non-Markovian.

---

## Historical note: the founders rejected wave-function realism

All major founders — Lorentz, Einstein, de Broglie, Schrödinger, Bohr, Heisenberg, Born, Pauli,
Dirac — rejected treating the configuration-space wave function as physical ontology, chiefly
because it propagates in many-dimensional configuration space, not in physical space. Einstein's
December 1926 letter to Born complained explicitly about Schrödinger's waves in "3n-dimensional
space." The ontological view gained traction only in the 1950s through Bohm and Everett.

---

## Hidden Markov models

A **hidden Markov model (HMM)** is a non-Markovian stochastic process re-expressed as a Markovian
one by augmenting the system's configurations with unobservable **latent (hidden) variables**.
HMMs first appeared as "probabilistic functions of Markov chains" (Baum, Petrie 1966), named
"hidden Markov models" in unpublished lectures by Lee Neuwirth in 1970.

**Seven hallmark characteristics of HMM latent variables**:

| # | Name                    | Description                                                                   |
|---|-------------------------|-------------------------------------------------------------------------------|
| 1 | Abstraction             | Conceptually abstract                                                         |
| 2 | Non-uniqueness          | Admit diverse mathematical redefinitions                                      |
| 3 | Unobservability         | Unobservable in principle                                                     |
| 4 | Non-spatiality          | No notion of location in physical space                                       |
| 5 | No backreaction         | Evolve independently; insensitive to the physical configurations they "guide" |
| 6 | Multivariateness        | Often encompass many (infinitely many) degrees of freedom                     |
| 7 | Contingency             | Contingent initial conditions of their own                                    |

---

## The generic HMM construction

For any stochastic process with configurations Q(t) and probability density ρ(q,t), one can
introduce a latent "field" r(q,t) and define current densities Jᵢ such that:

- Continuity: ∂ₜρ = -Σᵢ ∂ᵢJᵢ
- Guiding equation: Q̇ᵢ(t) = Jᵢ(Q(t),t) / ρ(Q(t),t)

This makes any non-Markovian process look Markovian, with r(q,t) as the latent field. The field
r(q,t) satisfies **all seven** hallmark characteristics. The construction is so general, non-unique,
and empirically inaccessible that it is effectively a "parlor trick" — a collapse into triviality.

---

## The pilot wave satisfies all seven characteristics

| Characteristic     | Generic HMM field r(q,t)                 | de Broglie-Bohm pilot wave Ψ(q,t)                |
|--------------------|------------------------------------------|--------------------------------------------------|
| Abstraction        | Defined in abstract configuration space  | Configuration-space wave function                |
| Non-uniqueness     | Arbitrary constant; J ambiguity          | Deotto-Ghirardi ambiguity; FW gauge freedom      |
| Unobservability    | Only Q(t) is observed                    | Only particle positions are observed             |
| Non-spatiality     | No location in physical space            | Propagates in configuration space, not 3D space  |
| No backreaction    | r(q,t) evolves independently of Q(t)    | Pilot wave unaffected by particle positions      |
| Multivariateness   | Infinite DOF in configuration space      | Same                                             |
| Contingency        | Contingent initial conditions            | Contingent Ψ(q,t₀)                              |

> "If it walks like a duck, and quacks like a duck, and satisfies five additional characteristics
> of a duck, then what should one conclude?"

---

## Foldy-Wouthuysen gauge transformations

A **Foldy-Wouthuysen (FW) gauge transformation** is defined by an arbitrary time-dependent unitary
V(t) acting as:

```
|Ψ(t)⟩  →  V(t)|Ψ(t)⟩
A(t)     →  V(t)A(t)V†(t)
H(t)     →  V(t)H(t)V†(t) - iℏV(t)∂ₜV†(t)
```

All expectation values ⟨A(t)⟩ are preserved — FW transformations leave **all empirical
predictions invariant**. The Hamiltonian transforms like a **non-Abelian gauge connection**, not
like an observable. The Schrödinger equation is the gauge-covariant condition:

```
Dₜ|Ψ(t)⟩ = 0,    Dₜ ≡ ∂/∂t + (i/ℏ)H(t)
```

The state vector |Ψ(t)⟩ is **not gauge invariant**. This directly challenges ontological-monistic
views in which |Ψ⟩ is the fundamental ontology (e.g., many-worlds).

### FW gauge freedom in de Broglie-Bohm

For the subclass of FW transformations commuting with coordinates (acting as eiλ(q,t)/ℏ):

- ρ = |Ψ|² is gauge-invariant.
- Phase function: S → S + λ.
- Probability currents: Jᵢ → Jᵢ + ρ·Σⱼ μᵢⱼ∂ⱼλ.
- **Particle velocities: Q̇ᵢ(t) → Q̇ᵢ(t) + Σⱼ μᵢⱼ∂ⱼλ.**
- **Particle trajectories Q(t) are not gauge invariant.**

This connects to the **Deotto-Ghirardi ambiguity** (1998): different divergence-free additions to
the current give different guiding equations and different trajectories, all with identical
empirical predictions. The present work reveals this ambiguity is an instance of FW gauge
freedom — not ad hoc, but structural.

In standard gauge theories (electromagnetism, GR), gauge-non-invariant structures are not
assigned physical/ontological meaning. The pilot wave, particle velocities, and particle
trajectories all fail FW gauge invariance — a "potentially catastrophic ill-definiteness" for the
Bohmian ontological programme.

---

## Strocchi-Heslot phase spaces

The wave function Ψ(q,t), with real part X(q,t) and imaginary part Y(q,t), defines an
**infinite-dimensional phase space** (Strocchi 1966, Heslot 1985): the **Strocchi-Heslot phase
space**. The Schrödinger equation descends to a system of first-order Hamilton's equations on
this space.

General FW gauge transformations are **linear, time-dependent canonical transformations on the
Strocchi-Heslot phase space**. The Strocchi-Heslot phase space admits infinitely many canonical
frames. Unlike for particles — where observations can select a preferred canonical frame (position
vs. momentum) — **no observable can single out a preferred canonical frame for the wave function**
(since the wave function is unobservable). There is no principled way to identify an ontological
canonical frame, hence no principled Bohmian ontology for the pilot wave.

---

## Interference: non-Markovianity, not wave ontology

Interference patterns (e.g., double-slit) are often cited as evidence for the ontological wave.
Counterarguments:

- Each run produces a **single landing site** — no pattern on a single run.
- The pattern is statistical, emerging over many runs.
- For multi-particle systems, the wave function is in **configuration space** (3N-dimensional),
  not physical space. The intuitive "wave through two slits" picture fails entirely.
- All empirically adequate formulations agree on landing-site statistics.

From the HMM perspective: interference is the statistical signature of an **underlying
non-Markovian stochastic process**. No physical wave is needed; the wave function is the latent
variable introduced to make the laws look Markovian.

---

## The Fourier epicycles analogy

Fourier epicycles for planetary retrograde motion are: abstract, unobservable, non-unique (the
Fourier expansion is fixed, but orbital kinematics under Newtonian mechanics replaces them with
a deeper causal picture), and formally convenient. Newton's theory removed them by identifying
the genuine causal structure.

> **"Wave functions are the epicycles of the modern age."**

The question becomes: what is the deeper non-Markovian theory for which wave functions are merely
the latent variables? The paper points to Barandes' indivisible stochastic process framework.

---

## Connection to the Barandes programme

The conclusion of the paper states:

> "Hidden Markov models are ultimately just formal ways of representing processes whose dynamics
> are non-Markovian. Perhaps when one takes physically fundamental non-Markovian processes and
> tries to shoehorn them into a Markovian paradigm, the result is quantum theory, with all its
> seemingly exotic features."

In the indivisible stochastic process framework:
- Physically fundamental: **indivisible stochastic processes** with transition matrix Γᵢⱼ(t) = |Uᵢⱼ(t)|².
- The unitary U(t) (and hence Ψ) is the latent variable making the process formally Markovian.
- Pilot waves = HMM latent variables introduced to represent non-Markovian laws in Markovian form.
- "Weak values" do not provide genuine empirical evidence for particle trajectories (see
  arXiv:2602.09380, arXiv:2602.07402).

---

## Sources

- Barandes, J.A. (2026). "Pilot-Wave Theories as Hidden Markov Models." arXiv:2602.10569.
  https://arxiv.org/pdf/2602.10569
- raw: wiki/raw/pilot-wave-hidden-markov.pdf
