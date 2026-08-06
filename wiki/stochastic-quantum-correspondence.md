---
title: "The Stochastic-Quantum Correspondence"
tags: [stochastic, quantum, correspondence, transition-matrices, unistochastic, born-rule, indivisibility, density-matrices, entanglement, measurement, decoherence, division-events, emergeables, beables, wave-function-collapse, category-problem, uncertainty-principle]
sources: [https://arxiv.org/pdf/2302.10778]
updated: 2026-08-05
---

# The Stochastic-Quantum Correspondence

Barandes (2023, published in *Philosophy of Physics*) establishes an exact correspondence between
a highly general class of stochastic processes and quantum theory. The central result: every quantum
system can be understood as a **physically realistic, configuration-space stochastic system** — one
whose dynamics is generically **temporally indivisible** — and every such indivisible system
reproduces all the formalism and empirical predictions of quantum theory. The Hilbert-space
apparatus — wave functions, density matrices, unitaries — is re-positioned not as ontology but as
a convenient mathematical representation of an underlying stochastic process.

This paper is the foundational publication of the Barandes programme. The later
[[Barandes: Quantum Systems as Indivisible Stochastic Processes]] (arXiv:2507.21192) is a
synthesis and extension; [[The Stochastic-Quantum Theorem]] (arXiv:2309.03085) provides the
formal proof that every indivisible stochastic process embeds in a unistochastic process.
Reading this paper gives the physical depth; 2507.21192 gives the cleaner conceptual arc.

## Indivisible stochastic processes — definitions

A stochastic process has two fixed ingredients:

1. **Configuration space** C = {1, …, N} — the set of ontic states the system can occupy. Each
   configuration is a definite physical state.
2. **Transition maps** Γᵢⱼ(t ← t₀) = p(i, t | j, t₀) — the conditional probability that the system
   is in configuration i at target time t, given that it was in configuration j at conditioning time t₀.

These transition maps act linearly on standalone probability distributions {pⱼ(t₀)}:

```
pᵢ(t) = Σⱼ Γᵢⱼ(t ← t₀) · pⱼ(t₀)
```

A process is **divisible** if for any intermediate time t₂ between t₁ and t₃:

```
Γ(t₃ ← t₁) = Γ(t₃ ← t₂) · Γ(t₂ ← t₁)        (divisibility / Chapman-Kolmogorov)
```

A process is **indivisible** if no valid intermediate factorisation exists — the inverse of a
stochastic matrix is only stochastic if both are permutation matrices, so generic stochastic
matrices cannot be factored through an intermediate time. See [[Temporal Divisibility]].

## The dictionary: the core of the correspondence

The stochastic-quantum correspondence is expressed as an exact **dictionary** between stochastic
and Hilbert-space quantities. For a quantum system with N-dimensional Hilbert space and unitary
time-evolution operator U(t ← 0):

**Equation (12/30):**
```
Γᵢⱼ(t ← 0) = |Uᵢⱼ(t ← 0)|²
```

More invariantly, using configuration projectors Pᵢ = |i⟩⟨i|:

**Equation (15/31):**
```
Γᵢⱼ(t ← 0) = tr( U†(t ← 0) · Pᵢ · U(t ← 0) · Pⱼ )
```

This is the **Born rule in disguise**: the probability that the system transitions from
configuration j to configuration i is exactly the squared modulus of the corresponding unitary
matrix entry. The Born rule is not an additional postulate — it is built into the dictionary.

The transition matrix Γ derived this way is called a **unistochastic matrix**: a matrix whose
entries are modulus-squares of entries of a unitary matrix. Every unistochastic matrix is doubly
stochastic (rows and columns both sum to 1). The term was introduced by Horn (1954).

## Why unitary evolution is inevitable: Stinespring dilation

A general indivisible stochastic process has a transition map Γ(t ← 0) that need not be
unistochastic. But the **Stinespring dilation theorem** (Stinespring 1955) implies that any such
Γ can be recovered by marginalising a *larger* unistochastic system over an ancilla configuration
space C′:

```
Γᵢⱼ(t ← 0) = Σᵢ′ Γ̃₍ᵢ,ᵢ′₎₍ⱼ,ⱼ′₎(t ← 0)        (marginalisation over ancilla)
```

where Γ̃ is unistochastic (i.e., derived from a unitary Ũ). The ancilla need not be physical. This
result establishes the **inevitability of unitary time evolution in quantum theory**: any sufficiently
general indivisible stochastic process is representable as the marginal of a unistochastic process.

## The Schrödinger equation, von Neumann equation, and Hamiltonian all emerge

Given a differentiable unitary U(t ← 0), one can define a self-adjoint **Hamiltonian**:

```
H(t) ≡ iℏ · (∂U/∂t) · U†(t ← 0)
```

The dictionary (eq. 15) then yields the full quantum equations of motion:

- **Schrödinger equation**: iℏ ∂Ψ/∂t = H(t)Ψ(t)
- **von Neumann equation**: iℏ ∂ρ/∂t = [H(t), ρ(t)]
- **Ehrenfest equation**: d⟨A⟩/dt = (i/ℏ)tr([H,A]ρ) + tr((∂A/∂t)ρ)

These equations — which are conventionally postulated — emerge automatically from the requirement
that a stochastic transition matrix be expressible via the dictionary. The commutators are genuine
matrix commutators (not Poisson brackets), arising from the non-diagonal nature of the unitary.

## Interference: why divisibility fails

For a unistochastic process, the indivisibility of Γ is explicit. Define a relative time-evolution
operator:

```
U(t ← t′) ≡ U(t ← 0) · U†(t′ ← 0)
```

This is unitary and satisfies U(t ← 0) = U(t ← t′) · U(t′ ← 0) at the amplitude level. But the
corresponding transition matrices **do not** compose:

```
Γᵢⱼ(t ← 0) = |Uᵢⱼ(t ← 0)|²
             = |Σₖ Uᵢₖ(t ← t′) Uₖⱼ(t′ ← 0)|²
             ≠ Σₖ |Uᵢₖ(t ← t′)|² · |Uₖⱼ(t′ ← 0)|²
             = Σₖ Γᵢₖ(t ← t′) · Γₖⱼ(t′ ← 0)
```

The cross-terms from squaring the coherent sum are **quantum interference**. They arise because
the unitary composes at the amplitude level before the modulus-square is taken. Forcing divisibility
at the probability level would require negative matrix entries — not a failure of probability theory
but a symptom of demanding a divisible structure where none exists. See [[Kolmogorov Probability Theory]].

## Division events and why Markov chains emerge macroscopically

A **division event** at time t′ occurs when a subject system S interacts with an environment E
in a way that makes t′ an effective new conditioning time: after t′, the subject system's transition
matrix ΓS(t ← 0) factorises as:

```
ΓS(t ← 0) = ΓS(t ← t′) · ΓS(t′ ← 0)
```

Division events arise from the interaction with a sufficiently large, noisy environment — the
environment carries away the correlations encoded in the off-diagonal (coherence) terms, making
them unavailable for future interference. This is precisely **decoherence** viewed through the
stochastic lens:

> "Decoherence is nothing more than the mundane leakage of correlations into the environment
> when viewed through the lens of the Hilbert-space formulation." (§3.8)

When division events occur regularly on a characteristic timescale δt and the dynamics is
time-homogeneous, the subject system's transition matrix after n steps is:

```
ΓS(n δt ← 0) = (ΓS)ⁿ
```

which is a **discrete-time Markov chain**. This gives a theoretical explanation for the ubiquity
of Markovian dynamics in macroscopic, real-world stochastic systems: division events driven by
environmental interaction effectively break the indivisible dynamics into Markov steps.

## Entanglement without non-locality

For a composite system AB, entanglement is identified with the failure of the joint transition
matrix to tensor-factorize. Before interaction at time t′:

```
ΓAB(t ← 0) = ΓA(t ← 0) ⊗ ΓB(t ← 0)        for 0 ≤ t < t′
```

After interaction begins at t′, the joint transition matrix fails to factorize:

```
ΓAB(t ← 0) ≠ ΓA(t ← 0) ⊗ ΓB(t ← 0)        for t > t′
```

This non-factorization persists even if A and B are subsequently moved far apart — giving the
*appearance* of nonlocal stochastic dynamics. But if a division event occurs at t″ > t′ and the
subsystems do not interact after t′, the relative transition matrix ΓAB(t ← t″) will tensor-factorize
again, restoring independence.

**Crucially**: this is entirely local. The apparent nonlocality is a feature of the *cumulative*
(indivisible) transition matrix encoding correlations from the past interaction — not a signal
propagating faster than light. Questions of causation and locality are explicitly deferred to
future work (which appears in arXiv:2402.16935).

## Beables and emergeables: two kinds of observable

The paper introduces a sharp distinction between two kinds of observable:

**Beables** (term from Bell): genuine random variables that correspond directly to the system's
configuration space. They are represented by **diagonal** matrices in the chosen basis. They
express how the system physically *is* at any moment.

**Emergeables**: self-adjoint matrices that are **non-diagonal** in the configuration basis.
They do not have a transparent interpretation at the level of C but represent emergent patterns
in the overall stochastic dynamics — they show up as measurement outcomes in a measuring device.
Examples include momentum, spin components in off-diagonal bases.

The emergence of non-diagonal observables satisfying the Born rule (eq. 78) is a key result:
non-commuting observables are not postulated but emerge from the stochastic-quantum correspondence.
In keeping with the Bell-Kochen-Specker theorem, indivisible quantum theory is manifestly
contextual: a system's beables belong to a specific measurement context, and various emergeables
belong to other contexts.

## Measurement: three criteria for a good measuring device

A measuring device D is modelled as an ordinary physical system (not a special axiom). Good
measuring devices must satisfy three criteria:
1. At least as many configurations as possible measurement outcomes.
2. Dynamics that produces the correct final correlations between subject system and device.
3. **Strong contact with a noisy environment**, generating a robust division event at the
   conclusion of the measurement interaction.

Criterion 3 is the key: without environmental contact, one obtains only a "latent measurement"
(Dicke 1989), not a genuine one. Macroscopic devices are automatically in strong contact with
environments — explaining why macroscopic measurements produce definite outcomes.

## Wave-function collapse as classical conditioning

After a measurement interaction produces a division event at t′, the subject system's future
probabilities conditioned on device outcome d(α′) are given by:

```
p(i, t | d(α′), t′) = tr(PᵢS · ρS|α′,t′(t))
```

where the **conditional density matrix** is:

```
ρS|α′,t′(t) = U(t ← t′) · P̃α′S · U†(t ← t′)
```

The collapsed density matrix uses the eigenprojector P̃α′S of the measured observable as the
post-measurement state — exactly the textbook projection postulate. But it is derived here purely
from **classical Bayesian conditioning** on the measurement outcome, without invoking any dynamical
collapse law.

> "The phenomenon of wave-function collapse therefore reduces to a prosaic example of conditioning."
> (§4.3)

An observer who does not know the measurement result should use the unconditioned density matrix,
which is a probabilistic mixture of the conditional density matrices weighted by outcome probabilities
— also textbook quantum mechanics. Both cases follow from ordinary probability theory.

## The uncertainty principle: stochastic interpretation

The Heisenberg-Robertson uncertainty principle ΔÃ ΔB̃ ≥ ½|tr(i[ÃB̃ − B̃Ã]ρ)| follows from
any standard proof and is reproduced automatically. The stochastic picture adds physical meaning:
if the system has a definite configuration (definite beable value) at time 0, the indivisible
stochastic dynamics will generically lead to spread in the outcomes of measuring an emergeable
B̃ at time t′. Measuring B̃ forces a division event, inevitably disturbing the system's configuration
— a concrete physical mechanism underlying the uncertainty principle.

## The category problem

Textbook quantum mechanics (Dirac-von Neumann axioms) makes predictions only about a narrow
category: **measurement outcomes and their probabilities**. But scientists throughout the natural
sciences speak of phenomena that *happen* — genetic mutations, cosmic events, chemical reactions
— with **happening probabilities**, not measurement-outcome probabilities.

This is the **category problem**: textbook quantum theory cannot, strictly speaking, predict that
anything *happens* outside of a measurement interaction. Decoherence and thermodynamic limits
do not close the categorical gap, because at every finite stage they still reference only
measurement-outcome probabilities.

The stochastic-quantum correspondence resolves it: systems have definite configurations at all
times; transitions happen with definite probabilities; these are happening probabilities, not
measurement probabilities. Measurement-outcome probabilities become a special case (when the
"happening" is a change in a measuring device's configuration).

## The wave function is nomic, not ontic or epistemic

A key interpretational claim: the wave function Ψ (or the unitary U) has a **law-like (nomic)**
character, not an ontic one. It is defined as part of the time-evolution operator (the dynamical
law), not as a physical object in configuration space. This places indivisible quantum theory
**outside** the ontological models framework of Harrigan and Spekkens (2010), and means the
PBR theorem (Pusey, Barrett, Rudolph 2012) does not apply.

Comparison with other frameworks:

| Framework               | Definite states? | Collapse?        | Non-local?          | Wave function status      |
|-------------------------|------------------|------------------|---------------------|---------------------------|
| Textbook (Dirac-von N.) | No               | Physical axiom   | Yes (implicitly)    | Ontic (primary)           |
| Copenhagen              | No               | Info update      | No                  | Epistemic (tool)          |
| Many-Worlds (Everett)   | Yes (all branches)| No              | No                  | Ontic (branching)         |
| Bohmian mechanics       | Yes (+ pilot wave)| No (guiding)    | Yes (preferred frame)| Ontic (pilot field)      |
| Stochastic collapse (GRW)| Yes             | Physical (stochastic)| No              | Ontic (modified dynamics) |
| Modal interpretations   | Yes              | No               | Varies              | Mixed                     |
| **Indivisible QT (this)**| **Yes (configs)**| **Bayesian**   | **No**              | **Nomic (law-like)**      |

Key contrasts:
- **vs. Bohmian mechanics**: no guiding equation, no preferred foliation, genuinely indeterministic,
  works for all quantum systems (not just fixed-N particles), no explicit Lorentz violation.
- **vs. Many-Worlds**: no branching, no fundamental wave function ontology, genuinely stochastic.
- **vs. GRW**: no modification of quantum dynamics, no new constants of nature.
- **vs. modal interpretations**: configurations are elements of classical configuration spaces, not
  abstract Hilbert-space features; avoids ontological instabilities of modal interpretations.

## Practical applications beyond foundations

The stochastic-quantum correspondence is not only foundational:

- **Non-Markovian modelling**: Hilbert-space methods can construct highly general stochastic processes
  without Markov assumptions — potential applications in turbulence, finance, biology.
- **Canonical quantization**: generalising a classical system from deterministic to stochastic dynamics
  automatically produces quantum behaviour — offering cleaner techniques for coupling classical and
  quantum systems.
- **Representations of QM**: the stochastic picture joins Hilbert-space, path-integral, and
  quasi-probability (Wigner) as a fourth distinct formulation, each with different strengths.

## Key points

- Every quantum system is an indivisible stochastic process on a classical configuration space.
- The dictionary Γᵢⱼ(t←0) = |Uᵢⱼ(t←0)|² = tr(U†PᵢUPⱼ) is the core of the correspondence.
- Born rule, Schrödinger equation, von Neumann equation, uncertainty principle all emerge; none are
  postulated.
- Stinespring dilation makes unitary time evolution inevitable from the stochastic picture.
- Division events = decoherence-induced new conditioning times; they produce Markov behaviour
  macroscopically.
- Entanglement = failure of joint transition matrix to tensor-factorize after interaction; apparent
  but not true non-locality.
- Beables (diagonal, ontic) vs. emergeables (non-diagonal, contextual, emergent).
- Wave-function collapse = classical conditioning on measurement outcome at a division event.
- The category problem (textbook QM only predicts measurement outcomes) is resolved: systems
  always have definite configurations with genuine happening probabilities.
- The wave function is nomic (law-like), not ontic or epistemic; PBR theorem does not apply.

## On the proper/improper mixture distinction

[[Adler: Why Decoherence Has Not Solved the Measurement Problem]] (arXiv:quant-ph/0112095)
argues decoherence produces an *improper* mixture — a mathematical artefact of partial trace,
not a genuine probability distribution over definite outcomes. The ISP framework escapes this
critique: since configurations are always definite, the mixture is always *proper* — the
Born-rule probabilities describe genuine ignorance about which configuration the system
occupies, not a superposition of coexisting branches. The measurement problem is dissolved
not by modifying dynamics but by starting with an ontology in which definite facts always
exist. See experiment [[W02 — Division Events]] for the residual tension.

## Sources

- Barandes, J.A. (2023). "The Stochastic-Quantum Correspondence." *Philosophy of Physics* 3(1): 8. arXiv:2302.10778. https://arxiv.org/pdf/2302.10778
- raw: wiki/raw/stochastic-quantum-correspondence.pdf
