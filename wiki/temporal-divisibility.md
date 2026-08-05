---
title: Temporal Divisibility
tags: [divisibility, chapman-kolmogorov, stochastic, markov, indivisibility, quantum, cp-divisibility, p-divisibility, non-markovian]
sources: [https://arxiv.org/pdf/2507.21192, https://arxiv.org/pdf/1505.01385]
updated: 2026-08-03
---

# Temporal Divisibility

Temporal divisibility is the property of a stochastic process whereby its
transition probabilities over any time interval factorise through intermediate
times. It is the defining property of classical Markov chains and — crucially —
an *assumption* that goes beyond [[Kolmogorov Probability Theory|Kolmogorov's axioms]].
Barandes (2025) shows that quantum mechanics violates it while remaining fully
Kolmogorov-valid. Breuer et al. (2016) show that the same concept, lifted to the
quantum channel level, defines the boundary between Markovian and non-Markovian
open quantum systems.

## Classical divisibility and the Chapman-Kolmogorov equation

A classical stochastic process with transition matrix T is **temporally divisible**
if, for any t₁ < t₂ < t₃:

```
T(c, t₃ | a, t₁) = Σ_b T(c, t₃ | b, t₂) · T(b, t₂ | a, t₁)
```

In matrix form: **T(t₃, t₁) = T(t₃, t₂) · T(t₂, t₁)**. This is the
**Chapman-Kolmogorov equation**. It says the process "passes through" any intermediate
time in a classically meaningful way — the probability of going from a to c equals
the sum over all possible intermediate states b.

All classical Markov chains satisfy this by construction. It underlies:
- Matrix multiplication as the composition rule for transition matrices
- The Markov property (memorylessness given the present state)
- Stationary distribution theory (π·P = π)
- Marginalisation over hidden states (e.g. trace-chain reduction)

**Divisibility is an assumption layered on top of [[Kolmogorov Probability Theory]],
not a consequence of the axioms.**

## Classical indivisibility (Barandes)

A process is **indivisible** if no intermediate time t₂ yields a valid (non-negative,
normalised) factorisation. Forcing divisibility on an indivisible process requires
negative entries in the intermediate transition matrices — which are not valid
probabilities.

Barandes (arXiv:2507.21192) shows this is precisely what quantum mechanics is:

- Quantum joint probabilities **are** strictly non-negative Kolmogorov-valid.
- Quantum transition matrices **do not** factorise through intermediate times.
- The culprit is quantum interference: U(t₃,t₁) = U(t₃,t₂)·U(t₂,t₁) is a coherent
  amplitude-level product; squaring to get probabilities introduces cross-terms that
  prevent factorisation.

Therefore quantum mechanics is an indivisible stochastic process — not a failure of
probability. See [[Barandes: Quantum Systems as Indivisible Stochastic Processes]].

## Quantum divisibility: CP- and P-divisibility (Breuer et al.)

For open quantum systems, the analogous concept operates at the level of quantum
dynamical maps. A dynamical map Λ_t (a family of CPTP maps describing reduced
system evolution, with Λ₀ = identity) is **divisible** if for all t ≥ s ≥ 0:

```
Λ_t = V_{t,s} · Λ_s
```

where V_{t,s} is the intermediate propagator from s to t. The nature of V_{t,s}
determines the type of divisibility:

### CP-divisibility

V_{t,s} is **completely positive** and trace-preserving (CPTP) for all t ≥ s.

- **Quantum analogue of Chapman-Kolmogorov**: CP-divisibility is the direct quantum
  generalisation of the classical divisibility condition.
- **Lindblad connection**: a time-dependent GKSL master equation generates a
  CP-divisible map if and only if all decay rates γᵢ(t) ≥ 0 at all times.
- **Physical meaning**: the system's evolution from any intermediate time onward
  is a physically valid quantum channel — no information flows back from the environment.

### P-divisibility

V_{t,s} is **positive** (but not necessarily completely positive) for all t ≥ s.

- Weaker than CP-divisibility.
- Maps physical states to physical states for the system alone, but may fail when
  the system is entangled with an ancilla.
- CP-divisibility ⟹ P-divisibility, but not vice versa.

### Summary of the hierarchy

```
CP-divisible ⟹ P-divisible ⟹ divisible (as maps)
                                  ↕
                          classical Markov process
                          (Chapman-Kolmogorov holds)
```

## Non-Markovianity as divisibility failure

Breuer et al. use divisibility failure as the primary definition of quantum
non-Markovianity. Two key measures:

**RHP measure (Rivas-Huelga-Plenio):** A process is Markovian iff CP-divisible.
Non-Markovianity is quantified by how much V_{t,s} fails to be completely positive —
measured by the negativity of the Choi matrix of V_{t,s}.

**BLP measure (Breuer-Laine-Piilo):** Linked to P-divisibility failure. Any positive
TP map strictly contracts the trace distance between states:

```
D(V_{t,s}(ρ₁), V_{t,s}(ρ₂)) ≤ D(ρ₁, ρ₂)
```

If P-divisibility fails, the trace distance can **increase** — information flows back
from environment to system. This backflow is the hallmark of non-Markovian dynamics.

## Two senses of indivisibility

| Context | What is indivisible | Consequence |
|---|---|---|
| Barandes (classical prob.) | Transition probability matrices over physical states | Quantum interference; no negative probabilities needed |
| Breuer et al. (open systems) | Quantum dynamical maps (CPTP channels) | Non-Markovian memory effects; information backflow |

These are related but distinct. Barandes' indivisibility applies to a closed quantum
system evolving unitarily, mapped onto a classical state space. Breuer's non-Markovianity
applies to open systems where the environment is traced out, generating a reduced
map that may lack a valid intermediate factorisation as a quantum channel.

## Indivisibility and Bell's theorem

Temporal indivisibility has a direct consequence for [[Bell's Theorem and Nonlocality|Bell's theorem]].
Bell's local hidden-variable factorisation implicitly assumes that joint probabilities over spatially
separated measurement events can be decomposed through intermediate times — i.e., that the
Chapman-Kolmogorov equation holds. An indivisible process can be locally realistic and yet produce
correlations that violate Bell inequalities, because the LHV factorisation is the divisibility
condition in disguise. This is the **indivisibility loophole**: distinct from superdeterminism,
retrocausality, and detection inefficiency, it arises purely from dropping the divisibility axiom
that Kolmogorov never imposed.

## Key points

- Classical divisibility = Chapman-Kolmogorov factorisation through intermediate times.
- It is an assumption beyond [[Kolmogorov Probability Theory|Kolmogorov's axioms]].
- Quantum mechanics (closed, unitary) is classically indivisible: valid joint probabilities, no valid intermediate factorisation.
- For open quantum systems, CP-divisibility is the quantum analogue of Chapman-Kolmogorov; its failure defines non-Markovian dynamics.
- P-divisibility failure signals information backflow from environment to system.
- Both senses of indivisibility are signatures of memory — the process cannot be decomposed into independent forward steps.
- Indivisibility provides a local-realist loophole to [[Bell's Theorem and Nonlocality|Bell's theorem]] — see [[Barandes: Quantum Systems as Indivisible Stochastic Processes]].

## Sources

- Barandes, J.A. (2025). "Quantum Systems as Indivisible Stochastic Processes." arXiv:2507.21192. https://arxiv.org/pdf/2507.21192
- Breuer, H.-P., Laine, E.-M., Piilo, J., Vacchini, B. (2016). "Non-Markovian dynamics in open quantum systems." *Rev. Mod. Phys.* 88, 021002. arXiv:1505.01385. https://arxiv.org/pdf/1505.01385
