---
title: "Adler: Why Decoherence Has Not Solved the Measurement Problem"
tags: [measurement-problem, decoherence, proper-mixture, improper-mixture, collapse, born-rule, GRW, trace-dynamics]
sources: [https://arxiv.org/pdf/quant-ph/0112095]
updated: 2026-08-06
---

# Adler: Why Decoherence Has Not Solved the Measurement Problem

Adler (2003, arXiv:quant-ph/0112095) argues — against P.W. Anderson and others — that
environmental decoherence does not solve the quantum measurement problem. The paper defines
the gap precisely: decoherence produces an **improper mixture** (a mathematical artefact
of tracing out the environment), not the **proper mixture** (genuine ignorance about a
single definite outcome) that would constitute a solution.

This is a key reference for experiment [[W02 — Division Events]], but with an important
caveat: Adler's argument targets collapse theories and decoherence-based approaches.
Barandes' ISP framework ([[The Stochastic-Quantum Correspondence]]) escapes the argument
via a different route — see below.

---

## The Proper / Improper Mixture Distinction

After decoherence, the reduced density matrix of system + apparatus is approximately diagonal:

```
ρ_SA ≈ Σᵢ |cᵢ|² |ψᵢ⟩|Aᵢ⟩⟨ψᵢ|⟨Aᵢ|
```

This looks like a classical probability distribution over outcomes. But it is an
**improper mixture**: a mathematical convenience obtained by tracing out the environment.
The actual global state is still:

```
|Ψ⟩ = Σᵢ cᵢ |ψᵢ⟩|Aᵢ⟩|Eᵢ⟩
```

— a pure entangled superposition. Nature does not "trace itself out." All branches still
physically coexist. The improper mixture tells us what predictions to make *as if* only one
outcome occurred, but it does not say which one did, or why only one does.

A **proper mixture** would be: the system is definitely in state |ψⱼ⟩ for some j, and
|cⱼ|² is the probability of each j before we look. A proper mixture represents genuine
classical ignorance about a definite pre-existing fact.

**Adler's gap:** decoherence cannot transition an improper mixture into a proper one,
because the underlying dynamics are linear and unitary — which cannot turn a pure state
into a genuine mixed state.

---

## What Adler Says Is Required

A genuine solution requires physics beyond unitary quantum mechanics:

1. **Non-linearity:** the equations must allow a superposition to collapse to a definite state
2. **Stochasticity:** collapse must be genuinely random, producing Born-rule statistics
3. **Scale-dependence:** negligible for microscopic systems, dominant for macroscopic ones

Adler points to GRW / CSL collapse theories and his own Trace Dynamics as examples of
theories that provide the required mechanism. Without such a mechanism, the measurement
problem is not solved — it is relocated to the interpretation of the reduced density matrix.

---

## How the ISP Framework Responds

The ISP ([[Barandes: Quantum Systems as Indivisible Stochastic Processes]]) is neither a
collapse theory nor a decoherence-based interpretation. It escapes Adler's argument by a
different route:

**The ISP's answer:** Systems have **definite configurations at all times**. The reduced
density matrix's diagonal entries |cᵢ|² are not probabilities of something-that-might-happen
but *happening probabilities* — genuine frequentist probabilities for transitions that
actually occur. The system is always in one configuration; the density matrix is a
computational tool for calculating these probabilities.

**Implication for Adler's proper/improper distinction:**
- In the ISP framework, the mixture was *always* proper — the system was always in a
  definite configuration, and the reduced density matrix's diagonal just tells you how to
  update your knowledge. There is no moment at which an improper mixture needs to become
  proper, because the system was never genuinely in superposition at the ontic level.
- The "superposition" is a feature of the wave function, which is nomic (law-like), not
  ontic — see [[The Stochastic-Quantum Correspondence]], §5.
- Division events are the moments at which conditioning becomes appropriate (when the
  measuring device's configuration is determined by the interaction), not moments at which
  collapse occurs.

**The residual question:** If configurations are always definite, what mechanism ensures
the *correct* configuration (one with probability |cᵢ|²) is selected? The ISP answer is:
the stochastic process itself. The transition matrix Γ gives the correct probabilities. But
*why* does the process pick one configuration rather than another is treated as a primitive
brute fact of the stochastic dynamics — the same answer given by any genuinely stochastic
interpretation (including GRW, minus the modified dynamics).

This is not a criticism unique to ISPs: classical stochastic mechanics (coin flips,
radioactive decay) also treats the selection as primitive. The ISP is simply more explicit
about this than most interpretations.

---

## Assessment for W02

Adler's paper, while definitive against decoherence-as-measurement-solution, does NOT
directly threaten the ISP framework. Its target is different. The remaining tensions for
ISPs are:

1. **The basis question (W01):** "definite configurations" requires a chosen basis. Without
   a principled basis selection, "always definite" is vacuous. See [[W01 — Preferred Basis]].
2. **The primitive stochasticity:** the ISP posits genuine indeterminism without a mechanism.
   This is philosophically coherent (as in classical stochastic theories) but it does not
   "explain" the selection — it postulates it.
3. **Contextuality:** the "definite configuration" claim applies only to beables in the
   chosen basis. Emergeables remain contextual. See [[The Stochastic-Quantum Correspondence]].

Adler's preferred solution — Trace Dynamics — predicts deviations from standard QM at high
energies. ISPs do not modify QM, so they make no such predictions (strength and weakness).

---

## Key Points

- Decoherence produces an improper mixture (global pure state, local appearance of collapse).
  A proper mixture (genuine ignorance about a definite fact) requires more.
- Adler: genuine solution requires non-linear, stochastic dynamics beyond the Schrödinger
  equation (GRW, CSL, or Trace Dynamics).
- ISPs escape the argument: configurations are always definite; the mixture is always proper
  at the ontological level; the wave function is nomic, not ontic.
- Residual issue for ISPs: the selection of the actual configuration is a primitive brute
  fact. This is philosophically consistent but does not constitute an "explanation" of
  why that particular outcome occurred.

---

## Sources

- Adler, S.L. (2003). "Why decoherence has not solved the measurement problem: a response
  to P. W. Anderson." *Studies in History and Philosophy of Modern Physics* 34, 135.
  arXiv:quant-ph/0112095. https://arxiv.org/pdf/quant-ph/0112095
- d'Espagnat, B. (1976). *Conceptual Foundations of Quantum Mechanics*. 2nd ed.
  Benjamin/Cummings. [source of proper/improper mixture distinction]
- GRW: Ghirardi, G.C., Rimini, A., Weber, T. (1986). *Phys. Rev. D* 34, 470.
