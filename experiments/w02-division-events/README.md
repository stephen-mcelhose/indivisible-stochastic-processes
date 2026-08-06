# W02 — Division Events and the Measurement Problem

| Field        | Value                                                                          |
|--------------|--------------------------------------------------------------------------------|
| Severity     | 🟠 Serious (downgraded from 🔴 after research — ISP escapes Adler's critique via a different route) |
| Stage        | VERIFY                                                                         |
| Next action  | Assess whether "definite configurations always" is consistent with contextuality theorems (KS, W11) |
| Wiki pages   | stochastic-quantum-correspondence, adler-decoherence-measurement, barandes-indivisible-stochastic-processes |

---

## The Weakness (Original)

The framework dissolves the measurement problem by identifying collapse with Bayesian
conditioning at a division event. Division events require "strong contact with a noisy
environment" — which is decoherence by another name. But decoherence doesn't explain why
a single outcome occurs (Adler 2003). Therefore ISPs don't solve the measurement problem —
they just redescribe it.

---

## What We Found (Research Stage Complete)

**Barandes' actual answer is different from "decoherence solves the measurement problem."**

The distinction is the **category problem** (from stochastic-quantum-correspondence.md):

- **Textbook QM** predicts *measurement-outcome probabilities* — defined only relative to a
  measurement context.
- **ISPs** provide *happening probabilities* — objective transition probabilities for events
  that actually occur, independent of any measurement context.

Adler's critique ([[Adler: Why Decoherence Has Not Solved the Measurement Problem]]) targets
collapse theories and decoherence-as-solution. The proper/improper mixture distinction
does not apply to ISPs:

- ISPs say configurations are **always definite**. The system is always in one configuration.
- The reduced density matrix is always a *proper* mixture — genuine ignorance about which
  definite configuration the system occupies.
- Division events are moments for **conditioning** (classical Bayesian updating), not moments
  of physical collapse.
- There is no need to transition an improper mixture to a proper one, because the system
  was never in a superposition at the ontic level.

**The measurement problem sub-problems (Maudlin 1995):**

| Sub-problem                    | Barandes' answer                                                       |
|--------------------------------|------------------------------------------------------------------------|
| Why definite outcomes?         | Configurations always definite (primitive stochastic ontology)         |
| Why Born-rule probabilities?   | Derived from the stochastic-quantum theorem                            |
| Why do *we* see one outcome?   | Only one world — no branching. Measurement reveals pre-existing fact.  |

---

## Is the Weakness Resolved?

**Substantially yes — but a residual tension remains.**

The residual: **what selects which configuration actualises?** The ISP gives the probability
Γᵢⱼ for each transition. The actual selection is treated as a primitive brute fact of the
stochastic process — the same move made by GRW, classical stochastic mechanics, and any
genuinely indeterministic theory. This is philosophically legitimate, but it means ISPs
do not *explain* why outcome j occurred rather than k. They only provide the probability.

This is not a fatal weakness — it is the correct answer for any theory with genuine
ontic randomness. The comparison is:
- Classical coin flip: we don't explain *why* it lands heads, only give P = 1/2.
- ISP: same structure at the quantum level.

**The remaining open question (connects to W01 and W11):**
"Always definite configurations" requires a chosen basis. If the basis is contextual
(set by pointer variables), then the "always definite" claim is basis-relative — and
different observers/environments see different configurations. Does this undermine the
ontic realism claim? This ties directly to [[W01 — Preferred Basis]] and [[W11 — Contextuality]].

---

## Papers to Ingest

| Paper | Why needed | Reference |
|-------|-----------|-----------|
| Maudlin (1995) "Three measurement problems" | The canonical taxonomy: outcomes, probabilities, unique outcomes | Topoi 14, 7 |
| Bassi & Ghirardi (2003) "Dynamical reduction models" | GRW as comparison — ISP gives same primitive stochasticity without modifying dynamics | Phys. Rep. 379, 257 |

---

## Revised Experiment

The most informative experiment for W02 is not about decoherence — it's about whether
"definite configurations" is consistent with quantum interference.

> **Hypothesis:** An ISP in a superposition state (large interference matrix Δ) has the
> same empirical predictions as standard QM. The "definite configuration" is not observable
> until a division event. Before the division event, the system's actual configuration is
> unknowable — not because it doesn't exist, but because we can't measure it without
> creating a division event.
>
> **Test:** Simulate an ISP undergoing a double-slit-like interference experiment. Show
> that (a) the system has a definite configuration at each step, (b) the ensemble statistics
> reproduce the interference pattern, (c) conditioning on any intermediate measurement
> collapses the interference — exactly as in standard QM. Document this as an explicit
> demonstration that "definite configuration + no division event = full quantum interference."

**New primitives needed:**
- `Sample(Γ, p, rng) int` — single trajectory realisation from the stochastic process

---

## Stage Log

- [x] RESEARCH_GAP: Ingested Adler (2003); found ISP escapes via different route from decoherence
- [ ] VERIFY: Check consistency of "always definite" with KS contextuality (W11)
- [ ] EXPERIMENT_DESIGN: Refine hypothesis above; connect to W01 basis question
- [ ] EXPERIMENT_BUILD: Implement `Sample`; run interference simulation
- [ ] ANALYSIS: Record results; update wiki
