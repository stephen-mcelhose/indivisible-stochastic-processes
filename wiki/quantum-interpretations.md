---
title: Quantum Interpretations
tags: [interpretations, copenhagen, many-worlds, bohmian, qbism, relational-qm, consistent-histories, measurement-problem, decoherence, realism, foundations]
sources: [https://arxiv.org/pdf/1301.1069, https://arxiv.org/pdf/2507.21192]
updated: 2026-08-03
---

# Quantum Interpretations

The formalism of quantum mechanics — Hilbert spaces, unitary evolution, the Born rule — is
uncontroversially well-tested. What remains deeply contested is what that formalism *means*:
what it says about physical reality, the role of the observer, and the nature of probability.

This page maps the major interpretations and situates the Barandes indivisible-stochastic framework
among them. The primary landscape source is the Schlosshauer-Kofler-Zeilinger (SKZ) survey (2013),
which polled 33 physicists, philosophers, and mathematicians at a quantum foundations conference
in Traunkirchen, Austria. The poll is not a representative sample of the field — respondents were
self-selected experts — but it is the most cited snapshot of expert attitudes as of the early 2010s.

> **Reading note:** treat the poll data as a landscape map, not a verdict. The numbers measure
> sociological distributions, not epistemic weight. No interpretation below has zero merit because
> it scored 0% in one survey.

## The measurement problem

Every interpretation of quantum mechanics is, at root, a proposed answer to the **measurement
problem**. Quantum evolution is linear and unitary: superpositions do not spontaneously resolve
into definite outcomes. Yet measurements always produce definite outcomes. The problem is to explain
how and when (or whether) the transition from superposition to definiteness occurs.

SKZ poll on the measurement problem:

| View                                             | Respondents |
|--------------------------------------------------|-------------|
| Solved / will be solved in another way           | 39%         |
| A pseudoproblem                                  | 27%         |
| A severe difficulty threatening quantum mechanics | 24%         |
| Solved by decoherence                            | 15%         |

The spread is striking: from "it's not a real problem" (27%) to "it's a severe threat" (24%).
No consensus exists even on whether the problem is genuine.

### Decoherence and why it helps but does not fully solve the problem

Decoherence (interaction with an environment) rapidly suppresses quantum interference between
macroscopically distinct states. It explains *why* we don't observe macroscopic superpositions
and *why* the preferred pointer basis emerges — but it does not by itself select one branch as
actual. The full distribution of outcomes is still present in the universal wave function;
decoherence merely makes the off-diagonal terms experimentally inaccessible.

SKZ on decoherence:

| Role of decoherence                                          | Respondents |
|--------------------------------------------------------------|-------------|
| Important element of the solution, but not the full solution | 64%         |
| Solves the measurement problem                               | 15%         |
| Unrelated to the measurement problem                         | 15%         |

The near-consensus view: decoherence is necessary but not sufficient. The branching/selection
question is not answered by environment-induced superselection alone.

## The interpretations

### Copenhagen

**Support in SKZ poll: 42% (the plurality)**

The interpretation attributed to Bohr and Heisenberg — though "Copenhagen" covers a range of views
not always mutually consistent. Core commitments:

- The wave function is **epistemic**: it represents an observer's knowledge or predictive capacity,
  not a physical field in space.
- Quantum mechanics is inherently **operationalist**: it tells us what measurements will yield, not
  what systems "really are" between measurements.
- Classical concepts are required to describe the measurement apparatus; quantum mechanics applies
  to the microscopic system only.
- Wave-function collapse is a **formal update of information** (not a physical process) triggered
  by measurement.
- Complementarity: conjugate quantities (position/momentum, energy/time) cannot be simultaneously
  defined; each is real only in its own experimental context.

**Strength:** no measurement problem (collapse is just an update); consistent with all experiments.  
**Weakness:** the cut between classical apparatus and quantum system (the Heisenberg cut) is
vague; the framework is explicitly anti-realist about the quantum domain.

### Many-Worlds (Everettian)

**Support in SKZ poll: 18%**

Hugh Everett III (1957) proposed removing the collapse postulate entirely. The wave function always
evolves by the Schrödinger equation; measurement entangles the observer with the system, producing
a superposition of observer-system pairs each recording a different outcome. Different branches
**all exist** — the "many worlds."

- The wave function is **ontic**: it is the complete physical description of reality.
- Collapse does not occur; instead, the observer splits.
- Probability must be *derived* from the wave-function structure (the Born rule is not postulated
  but reconstructed, via decision theory arguments à la Deutsch-Wallace).
- Decoherence explains why branches don't interfere after splitting — it defines the branch
  structure.

**Strength:** fully realist and deterministic; no special collapse dynamics; naturally explains
quantum cosmology (no external observer required).  
**Weakness:** the preferred-basis problem (which decomposition into branches is physical?); the
meaning of probability when all outcomes happen; the ontological extravagance of vast multiplicity.

Adlam and Barandes ([[Against Many Worlds]], 2026) give a structural impossibility result: MWI
cannot obtain the Born rule via any of the three logically available routes (axiomatic,
deductive, inductive) without circularity or re-introducing hidden postulates. The deductive
route via decision theory (Deutsch-Wallace) is criticised for smuggling in the Born rule
through rationality axioms; the inductive route is criticised for requiring a branch measure
that presupposes Born-rule weighting.

### Bohmian mechanics (de Broglie–Bohm, pilot-wave)

**Support in SKZ poll: 0%**

Proposed by de Broglie (1927) and revived by Bohm (1952). Particles have definite positions at all
times, guided by a real "pilot wave" (the wave function) that evolves by Schrödinger's equation.

- Deterministic: there are no genuinely random events; randomness in measurement outcomes is
  epistemic (ignorance of exact initial particle positions).
- The wave function is ontic; positions are the additional hidden variables.
- Non-local: the pilot wave connects spatially separated particles instantaneously (in a preferred
  frame). Reproduces quantum statistics exactly; no measurement problem because the theory is
  deterministic throughout.
- Bell's theorem does not rule it out — Bohmian mechanics is explicitly non-local.

**Strength:** clear ontology (particles + wave); deterministic; reproduces all quantum predictions.  
**Weakness:** required non-locality; the wave function lives in high-dimensional configuration
space (not physical space), which raises questions about its ontological status; no clear
relativistic extension.

**Note:** Barandes' framework offers an alternative to the Bohmian impulse (realism + definite
states at all times) but without the pilot wave, without non-locality, and without configuration-
space ontology. See [[Barandes: Quantum Systems as Indivisible Stochastic Processes]].

### QBism (Quantum Bayesianism)

**Support in SKZ poll: 6–9% (depending on categorisation)**

Developed by Fuchs, Mermin, and Schack. The most thoroughly subjective interpretation:

- The quantum state is **an agent's personal, Bayesian degree of belief** about the outcomes of
  future measurements — not a property of the world, not even a shared epistemic state.
- Wave-function collapse is the agent **updating their beliefs** after experiencing an outcome.
  There is no objective collapse, no problem with instantaneous "action at a distance," because
  the wave function was never in the world to begin with.
- Quantum mechanics is understood as a set of normative rules an agent should use to place bets
  on their future experiences.
- QBism is strictly **anti-realist about quantum states** but need not be anti-realist about the
  external world (agents experience something real when they measure).

**Strength:** dissolves the measurement problem completely; no non-locality (since the wave
function is never physical); consistent with relativity.  
**Weakness:** each agent has their own wave function — intersubjective agreement becomes
mysterious; science seems to require a shared public ontology beyond individual bets.

### Relational quantum mechanics (Rovelli)

**Support in SKZ poll: 6%**

Carlo Rovelli (1996): physical properties are not absolute but **relational** — defined only
relative to another physical system. Every observer assigns a wave function to a system relative
to themselves; different observers may assign different states consistently.

- No preferred observer; any physical system can serve as a "reference."
- Collapse is relative: from the perspective of one observer, a system is collapsed; from another
  observer who has not interacted with the first, it is still in superposition.
- Motivated by analogy with special relativity: just as velocity is relative, quantum states are
  relative.
- There is no unique, God's-eye state of the universe.

**Strength:** eliminates the observer-as-special-entity problem; naturally handles quantum
cosmology; no branching required.  
**Weakness:** the relational structure of facts requires careful handling to avoid contradiction
(consistency across observers); the connection to measurement outcomes is less direct than in
operationalist views.

### Consistent (decoherent) histories

**Support in SKZ poll: 0%**

Developed by Griffiths, and generalised by Gell-Mann and Hartle. Assigns probabilities to entire
**histories** (sequences of events over time) rather than to states at a moment.

- A set of histories is **consistent** (or decoherent) if the interference terms between different
  histories in the set are negligible.
- Within a consistent set, standard Boolean logic and classical probability apply.
- Different consistent sets correspond to different (incompatible) classical descriptions; no
  single consistent set covers all possible descriptions simultaneously.
- No preferred observer; no collapse; designed for closed systems including the universe.

**Strength:** no measurement problem; applicable to cosmology without an external observer;
rigorous mathematical framework.  
**Weakness:** different consistent sets give genuinely incompatible descriptions of reality (the
"many frameworks" problem); critics argue this does not identify which history actually *occurred*.

### Information-theoretic interpretations

**Support in SKZ poll: 24% (second largest group)**

A cluster of views — including Brukner-Zeilinger, QBism-adjacent positions, and Wheeler's "it from
bit" — that take **information** as the primary ontological category.

- The quantum state encodes the maximal information an observer can extract about a system.
- Physical reality is constituted by information-theoretic relations, not material fields.
- Reconstruction programmes (Chiribella-D'Ariano-Perinotti, Hardy, Masanes-Müller) derive quantum
  mechanics from information-theoretic axioms.

**Strength:** motivates quantum information; makes contact with operational foundations; sidesteps
realism debates.  
**Weakness:** the reference class for "information" (information *for whom*?) must be specified to
avoid circularity; says little about ontology beyond the information layer.

### Objective collapse theories (GRW, CSL)

**Support in SKZ poll: 9%**

Ghirardi-Rimini-Weber (1986) and its successors (CSL — Continuous Spontaneous Localisation)
**modify** quantum mechanics: they add a non-linear, stochastic term to the Schrödinger equation
that causes spontaneous localisation of the wave function. Single particles collapse very rarely;
macroscopic objects collapse rapidly, explaining the classical-looking world.

- The only "interpretation" that actually changes the dynamics (testable differences in principle).
- Realist and collapse-physical: the wave function is ontic and does collapse.
- Predictions diverge from standard quantum mechanics at mesoscopic scales — ongoing experimental
  tests.

**Strength:** solves the measurement problem without invoking observers; makes testable predictions.  
**Weakness:** introduces ad hoc parameters; no satisfactory relativistic extension; faces questions
about the ontological status of the collapse (Penrose's gravitational collapse variant ties it to
quantum gravity).

## What physicists (dis)agree on

Key attitudes from SKZ (2013):

| Question                                        | Majority view                                               | Minority / contested                               |
|-------------------------------------------------|-------------------------------------------------------------|----------------------------------------------------|
| Ontological status of quantum state             | Epistemic (76%)                                             | Ontic (27%)                                        |
| Wave-function collapse                          | Formal information update (42%) / no collapse (39%)         | Physical process (9%)                              |
| Measurement problem severity                   | Solved or pseudoproblem (54%)                               | Severe difficulty (24%)                            |
| Decoherence                                     | Important but not sufficient (64%)                          | Solves it (15%) / irrelevant (15%)                 |
| Nature of reality                               | Real world, but properties not pre-defined (52%)            | Real world, pre-defined properties (15%)           |
| Local realism                                   | Must abandon locality (61%)                                 | Must abandon realism (15%)                         |
| Completeness of QM                              | Incomplete, deeper theory coming (48%)                      | Complete (42%)                                     |

**Areas of broad agreement:**
- The observer is a physical system like any other (61%); very few accept consciousness as special (6%).
- Decoherence is important but insufficient to fully dissolve the measurement problem.
- Local realism is untenable (Einstein was wrong: 64%).

**Areas of persistent disagreement:**
- Whether the quantum state is epistemic or ontic.
- Whether the measurement problem is real or a pseudoproblem.
- Which interpretation is correct — Copenhagen still leads but commands only a plurality.

## Where Barandes fits

The Barandes (2025) framework — [[Barandes: Quantum Systems as Indivisible Stochastic Processes]] — is
a **realist, no-collapse, indivisible stochastic process** interpretation. It does not map neatly
onto any of the above categories:

| Dimension                 | Barandes position                                                       |
|---------------------------|-------------------------------------------------------------------------|
| Quantum state status      | The stochastic transition matrix is real (ontic); the wave function is a computational tool |
| Collapse                  | Bayesian updating — no physical collapse, no branching                  |
| Hidden variables          | No: definite states at all times via the stochastic state space         |
| Non-locality              | No: locally realistic, but indivisible; Bell's loophole via [[Temporal Divisibility]] |
| Determinism               | No: genuinely stochastic transitions                                    |
| Measurement problem       | Dissolved: collapse = information update, no dynamical collapse needed  |
| Realism                   | Ontic realism about actual states; no pilot wave, no branching multiverse |

Contrasting with the survey taxonomy:

- **vs. Copenhagen:** Barandes is realist (definite states always); Copenhagen is anti-realist about
  the quantum domain between measurements.
- **vs. Many-Worlds:** Barandes has no branching and no universal wave function ontology; it is
  genuinely stochastic, not "apparent randomness via branching."
- **vs. Bohm:** Barandes is local; Bohm requires explicit non-locality. Barandes has no pilot wave
  and no configuration-space ontology.
- **vs. QBism:** Barandes is realist and intersubjective; the probabilities are objective
  (Kolmogorov-valid [[Kolmogorov Probability Theory|frequencies]]), not personal credences.
- **vs. Objective Collapse:** Barandes does not modify quantum dynamics; the Schrödinger equation
  is exactly right. The apparent "collapse" is Bayesian, not physical.

The most structurally distinctive feature: Barandes achieves local realism without hidden variables
(beyond the actual states) by identifying that [[Bell's Theorem and Nonlocality|Bell's theorem]]
implicitly assumes temporal divisibility — an assumption that Barandes drops without touching any
other axiom of [[Kolmogorov Probability Theory|probability theory]].

## The landscape as of 2025

The SKZ survey predates the 2015 loophole-free Bell tests and the mature Barandes programme.
Post-2015 context:

- Loophole-free Bell tests definitively closed detection and locality loopholes — ruling out all
  standard LHV models. This hardened the "must abandon local realism" majority.
- The indivisibility loophole (Barandes 2025) reopens the local-realist possibility on a new
  conceptual basis; it is not addressed by 2015 experiments.
- Quantum error correction and quantum computing matured — making information-theoretic views
  more practically grounded.
- Reconstructions of QM from operational axioms (Hardy, CDP) remain active and partly vindicate
  the information-theoretic plurality.

The measurement problem and the ontological status of the quantum state remain unresolved.

## Key points

- No consensus interpretation exists after 80+ years; Copenhagen holds a sociological plurality (42%).
- The measurement problem is contested at the level of whether it is real, not just how to solve it.
- Decoherence is widely accepted as necessary but not sufficient.
- The quantum state is mostly viewed as epistemic (76%), but significant realist minority exists.
- Local realism is widely abandoned in light of Bell experiments, with one notable exception: the
  indivisibility loophole.
- Barandes (2025) achieves local ontic realism without pilot waves, branching, or collapse dynamics,
  by identifying divisibility as the hidden assumption in Bell's theorem and in standard QM
  formulations.

## Sources

- Schlosshauer, M., Kofler, J., Zeilinger, A. (2013). "A Snapshot of Foundational Attitudes Toward Quantum Mechanics." *Stud. Hist. Phil. Mod. Phys.* 44, 222. arXiv:1301.1069. https://arxiv.org/pdf/1301.1069
- Barandes, J.A. (2025). "Quantum Systems as Indivisible Stochastic Processes." arXiv:2507.21192. https://arxiv.org/pdf/2507.21192
