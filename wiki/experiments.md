---
title: Open Experiments
tags: [experiments, adversarial, weaknesses, research-programme]
sources: []
updated: 2026-08-06
---

# Open Experiments

Adversarial research probing weaknesses in the Barandes ISP programme.
Full details (hypothesis, papers to ingest, stage log) live in
[`experiments/`](../experiments/) at the repo root — that is the single
source of truth. This page is a status mirror for wiki navigation only.

---

## Status table

| ID                                              | Title                                    | Severity | Stage               | Wiki page(s) under test                                            |
|-------------------------------------------------|------------------------------------------|----------|---------------------|--------------------------------------------------------------------|
| [W01](../experiments/w01-preferred-basis/)      | Preferred Basis                          | 🔴       | VERIFY              | [[Barandes: Quantum Systems as Indivisible Stochastic Processes]], [[Pilot-Wave Theories as Hidden Markov Models]], [[A Deflationary Account of Quantum Theory]] |
| [W02](../experiments/w02-division-events/)      | Division Events / Measurement Problem    | 🟠       | VERIFY              | [[The Stochastic-Quantum Correspondence]], [[Adler: Why Decoherence Has Not Solved the Measurement Problem]] |
| [W03](../experiments/w03-bell-loophole/)        | Bell Loophole Needs Precise Proof        | 🔴       | VERIFY              | [[Bell's Theorem and Nonlocality]], [[Norsen: Local Causality and Completeness — Bell vs. Jarrett]], [[New Prospects for a Causally Local Formulation of Quantum Theory]] |
| [W04](../experiments/w04-complex-numbers/)      | Complex Numbers Argument Weaker Than Renou | 🟠     | RESEARCH_GAP        | [[The Stochastic-Quantum Theorem]], [[A Deflationary Account of Quantum Theory]] |
| [W05](../experiments/w05-infinite-dimensions/)  | Infinite Dimensions and QFT Unaddressed  | 🟠       | RESEARCH_GAP        | [[Barandes: Quantum Systems as Indivisible Stochastic Processes]] |
| [W06](../experiments/w06-many-to-one/)          | Many-to-One Correspondence Underexplored | 🟠       | RESEARCH_GAP        | [[The Stochastic-Quantum Theorem]] |
| [W07](../experiments/w07-nomic-wavefunction/)   | Nomic Wave Function Evades PBR           | 🔵       | RESEARCH_GAP        | [[The Stochastic-Quantum Correspondence]] |
| [W08](../experiments/w08-causal-locality/)      | Causal Locality = No-Communication Thm   | 🟡       | RESEARCH_GAP        | [[New Prospects for a Causally Local Formulation of Quantum Theory]], [[The CHSH Game, Tsirelson's Bound, and Causal Locality]] |
| [W09](../experiments/w09-operational-reconstructions/) | No Engagement with Operational Reconstructions | 🟡 | RESEARCH_GAP | [[The Stochastic-Quantum Theorem]] |
| [W10](../experiments/w10-wigner-friend/)        | No Engagement with Wigner's Friend       | 🟡       | RESEARCH_GAP        | [[The Stochastic-Quantum Correspondence]], [[Quantum Interpretations]] |
| [W11](../experiments/w11-contextuality/)        | Contextuality Acknowledged But Undeveloped | 🟡     | RESEARCH_GAP        | [[The Stochastic-Quantum Correspondence]] |
| [W12](../experiments/w12-process-tensor/)       | Process Tensor Literature Absent         | 🟡       | RESEARCH_GAP        | [[Barandes: Quantum Systems as Indivisible Stochastic Processes]] |
| [W13](../experiments/w13-kolmogorov-scoping/)   | Kolmogorov-Valid Claim Needs Scoping     | 🟡       | RESEARCH_GAP        | [[Kolmogorov Probability Theory]] |
| [W14](../experiments/w14-phase-freedom/)        | Phase Freedom Hides Physical Content     | 🔵       | RESEARCH_GAP        | [[The Stochastic-Quantum Theorem]], [[The Stochastic-Quantum Correspondence]] |

---

## Severity legend

| Symbol | Meaning                                                             |
|--------|---------------------------------------------------------------------|
| 🔴      | Potentially fatal — directly undercuts a core claim                 |
| 🟠      | Serious — limits scope or novelty significantly                     |
| 🟡      | Citation gap — plausible claim, under-supported, fillable by ingest |
| 🔵      | Philosophical — genuine debate, not resolvable by physics alone     |

---

## Workflow

```
RESEARCH_GAP → VERIFY → EXPERIMENT_DESIGN → EXPERIMENT_BUILD → ANALYSIS
                                                                    ↓
                                                         ingest findings into wiki
                                                         mark experiment RESOLVED
```

When an experiment reaches ANALYSIS and produces findings:
1. Treat findings as a new source — run `llm-wiki ingest` on them
2. Propagate to the wiki pages listed in "Wiki page(s) under test"
3. Update Stage to **RESOLVED** (or open new experiments if deeper structure found)

## Sources

- [`experiments/README.md`](../experiments/README.md) — full weakness index and pipeline docs
