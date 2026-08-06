# Experiments — Adversarial Research Programme

This directory probes the weaknesses in the Barandes indivisible stochastic
process (ISP) programme, identified by a systematic critical review of the wiki.

The goal is not refutation for its own sake. It is to find where the programme
is solid (and strengthen the wiki), where it is incomplete (and extend it with
better citations and code), and where it may genuinely fail (and establish
computational experiments that expose the failure mode clearly).

---

## The Pipeline

Each weakness follows a fixed pipeline. A weakness advances forward; it is
never declared dead prematurely.

```
STAGE 1 │ RESEARCH_GAP
         │ The claim is under-cited or engages the wrong literature.
         │ Action: ingest the missing papers into the wiki.
         ▼
STAGE 2 │ VERIFY
         │ Re-read the wiki (with new literature) and re-assess.
         │ Does the weakness survive new information?
         │   → No: mark RESOLVED, document why in the stub README.
         │   → Yes: advance to STAGE 3.
         ▼
STAGE 3 │ EXPERIMENT_DESIGN
         │ Write down a precise, falsifiable hypothesis.
         │ Identify what computation or construction would test it.
         │ Stub the experiment file (even if unrunnable).
         ▼
STAGE 4 │ EXPERIMENT_BUILD
         │ Implement the experiment using existing stochastic/ primitives.
         │ Identify what new primitives are needed; add them.
         │ Run the experiment and record results.
         ▼
STAGE 5 │ ANALYSIS
         │ Interpret results. Update the wiki. Either:
         │   → Weakness refuted: document the resolution, propagate to wiki.
         │   → Weakness confirmed: document the finding, open new weaknesses
         │     if the experiment revealed deeper structure.
         │ Either way: don't stop. Every resolution generates new questions.
```

**Rule: never skip a stage.** A weakness cannot be declared resolved without
actually filling the research gap and verifying. An experiment cannot be built
without a written hypothesis.

---

## Severity Legend

| Symbol | Meaning                                                             |
|--------|---------------------------------------------------------------------|
| 🔴      | Potentially fatal — directly undercuts a core claim                 |
| 🟠      | Serious — limits scope or novelty significantly                      |
| 🟡      | Citation gap — plausible claim, under-supported, fillable by ingest |
| 🔵      | Philosophical — genuine debate, not resolvable by physics alone      |

---

## Weakness Index

| ID   | Title                                         | Severity | Stage               | Core claim attacked                              |
|------|-----------------------------------------------|----------|---------------------|--------------------------------------------------|
| W01  | [Preferred Basis Problem](w01-preferred-basis/) | 🔴      | VERIFY              | Systems have definite configs at all times       |
| W02  | [Division Events ≠ Solved Measurement Problem](w02-division-events/) | 🟠 | VERIFY | Measurement problem dissolved (ISP escapes Adler's critique; downgraded)  |
| W03  | [Bell Loophole Needs Precise Proof](w03-bell-loophole/) | 🔴 | VERIFY        | LHV factorisation = divisibility condition       |
| W04  | [Complex Numbers Argument Weaker Than Renou](w04-complex-numbers/) | 🟠 | RESEARCH_GAP | ℂ is necessary — derived from ISP structure     |
| W05  | [Infinite Dimensions and QFT Unaddressed](w05-infinite-dimensions/) | 🟠 | RESEARCH_GAP | Framework reproduces all quantum mechanics       |
| W06  | [Many-to-One Correspondence Underexplored](w06-many-to-one/) | 🟠 | RESEARCH_GAP    | ISP ↔ QM correspondence is well-defined          |
| W07  | [Nomic Wave Function Evades PBR](w07-nomic-wavefunction/) | 🔵 | RESEARCH_GAP    | PBR theorem does not apply                       |
| W08  | [Causal Locality = No-Communication Theorem](w08-causal-locality/) | 🟡 | RESEARCH_GAP | Improved causal locality is a new result        |
| W09  | [No Engagement with Operational Reconstructions](w09-operational-reconstructions/) | 🟡 | RESEARCH_GAP | ISP derives QM from probability + indivisibility |
| W10  | [No Engagement with Wigner's Friend](w10-wigner-friend/) | 🟡 | RESEARCH_GAP   | Definite configs at all times; no measurement problem |
| W11  | [Contextuality Acknowledged But Undeveloped](w11-contextuality/) | 🟡 | RESEARCH_GAP  | Non-commuting observables emerge naturally       |
| W12  | [Process Tensor Literature Absent](w12-process-tensor/) | 🟡 | RESEARCH_GAP     | ISPs capture full multi-time quantum content     |
| W13  | [Kolmogorov-Valid Claim Needs Scoping](w13-kolmogorov-scoping/) | 🟡 | RESEARCH_GAP | QM admits non-negative Kolmogorov distributions  |
| W14  | [Phase Freedom Hides Physical Content](w14-phase-freedom/) | 🔵 | RESEARCH_GAP   | Γᵢⱼ = \|Θᵢⱼ\|² is an identity, not a postulate  |

---

## Primitives Needed

As experiments are designed, new code primitives will be identified. Track them
here so the `stochastic/`, `unistochastic/`, `quantum/`, `bell/` packages are
built in the right order.

| Primitive                                    | Needed by    | Package        | Status  |
|----------------------------------------------|--------------|----------------|---------|
| BasisChange — recompute Γ under unitary rotation | W01, W14 | stochastic     | TODO    |
| IsOrthostochastic — check if Γ = \|Oᵢⱼ\|² for real O | W04   | unistochastic  | TODO    |
| Sample(Γ, p, rng) — single trajectory realisation from ISP | W02 | stochastic    | TODO    |
| BellCorrelator — compute CHSH value from joint Γ | W03      | bell           | TODO    |
| MultiTimeJoint — three-time joint distribution from ISP | W06 | stochastic    | TODO    |
| ContextualityWitness — KS-style colourability check | W11   | bell           | TODO    |
| ProcessMatrix — encode multi-time process as tensor | W12   | stochastic     | TODO    |

---

## Testing approach

All experiments use property-based testing: rather than checking specific examples, we
verify that algebraic laws hold for randomly generated matrices. See
[wiki: Property-Based Testing](../wiki/property-based-testing.md) for the methodology.
The Go library is `pgregory.net/rapid`.

## How to Advance a Weakness

```
# Step 1 — Fill the research gap
#   Use the llm-wiki skill to ingest the listed papers.

# Step 2 — Verify
#   Re-read the weakness README after ingest. Update the stage.
#   If resolved, write a resolution note and close.

# Step 3 — Design the experiment
#   Edit the weakness README, fill in the Hypothesis section.
#   Create experiment_test.go with a documented stub.

# Step 4 — Build
#   Implement using existing stochastic/ primitives.
#   If new primitives needed, add them first (with their own tests).

# Step 5 — Analyse
#   Run: go test ./experiments/wXX-name/... -v -count=1
#   Record findings in the weakness README. Update the wiki.
```

---

## Current Focus

**W04 — Complex Numbers** is the first experiment target.
- Research gap: ingest Renou et al. (2021, Nature 600, 625)
- Code experiment: for N=3, find a doubly-stochastic matrix that is
  unistochastic but not orthostochastic — the 3×3 all-ones/3 example
  from the Barandes theorem paper. Verify numerically.
- This is the most self-contained weakness and builds primitives
  (IsOrthostochastic) needed by other experiments.
