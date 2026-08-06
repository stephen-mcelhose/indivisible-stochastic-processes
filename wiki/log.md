# Wiki Log

<!-- Append-only. Never edit existing entries. -->

## [2026-08-03] init | wiki initialized at repos/indivisible-stochastic-processes/wiki

## [2026-08-03] ingest | Barandes: Quantum Systems as Indivisible Stochastic Processes (arXiv:2507.21192)

New page: `barandes-indivisible-stochastic-processes.md`. First ingest; no existing pages to propagate to. Forward links created to (stub) pages: [[Kolmogorov Probability Theory]], [[Chapman-Kolmogorov Equation]], [[Quantum Interpretations]], [[Bell's Theorem and Nonlocality]].

## [2026-08-03] ingest | Hájek, "Interpretations of Probability" (SEP, 2023) + Kolmogorov (1933)

New page: `kolmogorov-probability-theory.md`. Sources: SEP https://plato.stanford.edu/entries/probability-interpret/ and Kolmogorov (1933). Propagated forward links from Barandes page now resolve.

## [2026-08-03] ingest | Breuer, Laine, Piilo, Vacchini — "Non-Markovian dynamics in open quantum systems" (Rev. Mod. Phys. 2016, arXiv:1505.01385)

New page: `temporal-divisibility.md`. Sources: Barandes (2507.21192) + Breuer et al. (1505.01385). Covers classical Chapman-Kolmogorov, Barandes indivisibility, and CP-/P-divisibility of quantum channels. Forward link from Barandes page now resolves.

## [2026-08-03] ingest | Brunner, Cavalcanti, Pironio, Scarani, Wehner — "Bell nonlocality" (Rev. Mod. Phys. 86, 419, 2014; arXiv:1303.2849)

New page: `bells-theorem-and-nonlocality.md`. Covers: Bell's theorem and LHV assumptions; CHSH inequality and Tsirelson bound (2√2); local/quantum/no-signaling polytope hierarchy; all standard loopholes (detection, locality, freedom-of-choice/superdeterminism, retrocausality, memory, coincidence-time); the Barandes indivisibility loophole (not in Brunner et al.); loophole-free Bell tests (2015); device-independent applications (DI-QKD, randomness, self-testing). Forward-links from [[Barandes: Quantum Systems as Indivisible Stochastic Processes]] and [[Temporal Divisibility]] now resolve. Back-propagation: added "Indivisibility and Bell's theorem" section to `temporal-divisibility.md`.

## [2026-08-03] ingest | Schlosshauer, Kofler, Zeilinger — "A Snapshot of Foundational Attitudes Toward Quantum Mechanics" (Stud. Hist. Phil. Mod. Phys. 44, 2013; arXiv:1301.1069)

New page: `quantum-interpretations.md`. Survey treated as landscape map; page synthesises descriptions of all 8 major interpretations (Copenhagen, Many-Worlds, Bohmian, QBism, Relational QM, Consistent Histories, Information-theoretic, Objective Collapse) with technical descriptions, poll data tables, discussion of the measurement problem and decoherence, areas of expert agreement/disagreement, and a dedicated section situating the Barandes framework. Forward-link from [[Barandes: Quantum Systems as Indivisible Stochastic Processes]] now resolves. No additional better source found — SKZ (2013) remains the canonical conference poll; more recent interpretations literature not flagged as superior source (no comprehensive update exists with equivalent breadth).

<!-- NOTE: paragraph below is an accidental duplicate of the bells-theorem entry (line 21), produced by a log editing error. Preserved here because log is append-only; treat as no-op. -->
New page: `bells-theorem-and-nonlocality.md`. Covers: Bell's theorem and LHV assumptions; CHSH inequality and Tsirelson bound (2√2); local/quantum/no-signaling polytope hierarchy; all standard loopholes (detection, locality, freedom-of-choice/superdeterminism, retrocausality, memory, coincidence-time); the Barandes indivisibility loophole (not in Brunner et al.); loophole-free Bell tests (2015); device-independent applications (DI-QKD, randomness, self-testing). Forward-links from [[Barandes: Quantum Systems as Indivisible Stochastic Processes]] and [[Temporal Divisibility]] now resolve. Back-propagation: added "Indivisibility and Bell's theorem" section to `temporal-divisibility.md`.

## [2026-08-03] lint | Full wiki audit (5 pages)

**Scope:** `barandes-indivisible-stochastic-processes.md`, `kolmogorov-probability-theory.md`, `temporal-divisibility.md`, `bells-theorem-and-nonlocality.md`, `quantum-interpretations.md`

### Orphans
None. Every content page is linked from at least two other pages.

### Unresolved wikilinks — FIXED
- `barandes-indivisible-stochastic-processes.md` line 35: `[[Chapman-Kolmogorov Equation]]` — no such page exists. Fixed → redirected to `[[Temporal Divisibility|Chapman-Kolmogorov equation]]`.

### Missing cross-links — FIXED
- `kolmogorov-probability-theory.md` "Interpretations of probability": named frequentist/Bayesian/propensity interpretations without linking to `[[Quantum Interpretations]]` where those choices map onto QM interpretation choices. Fixed → added link at end of the interpretations section.

### Index gaps
None. All 5 content pages appear in `index.md`.

### Contradictions
None found. Indivisibility loophole is described consistently across `barandes`, `temporal-divisibility`, and `bells-theorem-and-nonlocality`. Collapse-as-Bayesian-updating is consistently framed across `barandes` and `quantum-interpretations`.

### Stale claims
None. 2015 loophole-free Bell tests cited correctly. SKZ poll year (2013) correctly noted as pre-2015.

### Unfixed stubs (flagged for future ingests)
- `bells-theorem-and-nonlocality.md` mentions GHZ states and contextuality (Mermin-Klyshko, Svetlichny) without dedicated pages. Candidate: "Multipartite Entanglement and GHZ States."
- `quantum-interpretations.md` references decoherence as important but no dedicated decoherence page exists. Candidate: Zurek (2003) decoherence review or Joos et al.
- No dedicated "open quantum systems" page yet covers the Lindblad equation in full; `temporal-divisibility.md` covers CP/P-divisibility but not the Lindblad master equation itself.

## [2026-08-05] process | changed ingest process

Raw PDFs are now saved to `wiki/raw/<slug>.pdf` for every ingest. `pdftotext` extracts to `wiki/raw/<slug>.txt` for reading. The wiki page is written from the full extracted text (not a summarised fetch). Previous pages ingested without a raw PDF are flagged for backfill.

**Raw files lacking a PDF backup (pre-process-change):**
- `barandes-indivisible-stochastic-processes.md` — source: arXiv:2507.21192
- `kolmogorov-probability-theory.md` — sources: SEP + Kolmogorov (1933)
- `temporal-divisibility.md` — sources: arXiv:2507.21192 + arXiv:1505.01385
- `bells-theorem-and-nonlocality.md` — source: arXiv:1303.2849
- `quantum-interpretations.md` — source: arXiv:1301.1069

## [2026-08-05] ingest | Barandes — "The Stochastic-Quantum Correspondence" (arXiv:2302.10778, Philosophy of Physics 2023)

Raw: `wiki/raw/stochastic-quantum-correspondence.pdf` (719 KB), extracted to `wiki/raw/stochastic-quantum-correspondence.txt` (2177 lines). Full paper read before writing.

New page: `stochastic-quantum-correspondence.md`. Covers: the dictionary Γᵢⱼ(t←0) = |Uᵢⱼ(t←0)|² = tr(U†PᵢUPⱼ); unistochastic matrices; Stinespring dilation and inevitability of unitary evolution; emergence of Schrödinger, von Neumann, Ehrenfest equations; interference from amplitude composition before squaring; division events and Markovian macroscopic emergence; entanglement as non-factorization of joint transition matrix; beables vs. emergeables; three criteria for measuring devices; wave-function collapse as classical conditioning; uncertainty principle; the category problem; nomic wave function; comparison table of interpretations.

Propagated to: `barandes-indivisible-stochastic-processes.md` — added "Relation to earlier work" section with back-link. Index updated. Forward-link to [[The Stochastic-Quantum Theorem]] now resolved.

## [2026-08-05] ingest | Barandes — "The Stochastic-Quantum Theorem" (arXiv:2309.03085)

Raw: `wiki/raw/stochastic-quantum-theorem.pdf` (655 KB), extracted to `wiki/raw/stochastic-quantum-theorem.txt` (1969 lines). Full paper read before writing.

New page: `stochastic-quantum-theorem.md`. Covers: the formal definition of indivisible stochastic processes as tuple (C,T,T₀,Γ,p,A); hierarchy of dynamical structures (Markovian-homogeneous → indivisible dynamical → stochastic → unistochastic); why "configuration" not "state"; formal theorem statement ("every indivisible stochastic process is a subsystem of a unistochastic process"); proof via Γᵢⱼ = |Θᵢⱼ|² → dictionary (eq. 81) → density matrix → Kraus decomposition → Stinespring dilation → unistochastic process; corollaries (Hilbert spaces, ℂ, linearity, unitarity, Born rule as theorems not axioms); why complex numbers are necessary (unistochastic ≠ orthostochastic); classical dynamics as trivial case (permutation matrices); quantum computing advantage = access to indivisible dynamics; connection to Koopman-von Neumann formalism.

Propagated to: `stochastic-quantum-correspondence.md` — updated cross-reference from stub to resolved link. Index updated.

## [2026-08-05] ingest | Barandes — "New Prospects for a Causally Local Formulation of Quantum Theory" (arXiv:2402.16935)

Raw: `wiki/raw/causally-local-quantum-theory.pdf` (557 KB), extracted to `wiki/raw/causally-local-quantum-theory.txt` (1687 lines). Full paper read before writing.

New page: `causally-local-quantum-theory.md`. Covers: taxonomy of locality notions (signal-locality, action-at-a-distance, cluster decomposition, Einstein separability, Bell's local causality); Bell's 1981 principle — factorisation condition, decomposition into Outcome Independence + Parameter Independence; Bell's own suspicion of the mathematical formulation; Reichenbach's principle of common causes (hidden assumption in Bell's criterion); Unruh's observation about correlations from past interactions; unistochastic formulation review; directed conditional probabilities as causal structure via Bayesian networks; causal independence criterion (eq. 54); improved principle of causal locality (eq. 55); proof that QT satisfies it (UQR = UQ ⊗ UR → ΓQR = ΓQ ⊗ ΓR → independence); entanglement = causal influence from past local interaction; EPR revisited — Alice's marginal probability is independent of Bob's initial configuration; why Reichenbach fails for indivisible theories (no intermediate joint distributions); why wave-function paradigm is hostile to causal talk.

Propagated to: `bells-theorem-and-nonlocality.md` — added cross-reference and source entry. Index updated.

## [2026-08-05] ingest | Barandes, Hasan, Kagan — "The CHSH Game, Tsirelson's Bound, and Causal Locality" (arXiv:2512.18105)

Raw: `wiki/raw/chsh-causal-locality.pdf` (611 KB), extracted to `wiki/raw/chsh-causal-locality.txt` (945 lines). Full paper read before writing.

New page: `chsh-causal-locality.md`. Covers: CHSH game setup and win probability targets (Bell ≤ 75%; quantum ≈ 85.4%; PR boxes = 100%); why no-signaling is insufficient to derive Tsirelson's bound; the three postulates (configurations, time-directed stochastic laws, causal locality); formal definitions of causal independence (eq. 22-24); stochastic spacetime diagram of one game round (t₀→t₁→t₂→t₃→t₄); proof of Tsirelson's bound via causal locality → Ax ⊗ By factorisation → quantum CHSH operator → ⟨score⟩ ≤ 1/√2; comparison table (Bell/no-signaling/causal-locality/no-restriction); interference = qCor(t ← t′ ← t₀) discrepancy matrix; division events as dephasing channels; memory/non-Markovian subsystems and effective conditioning times; PR boxes ruled out; conjecture about quantum combs for non-Markovian conditional distributions.

Propagated to: `bells-theorem-and-nonlocality.md` — added cross-reference and source entry. Index updated.

## [2026-08-05] ingest | Barandes — "Pilot-Wave Theories as Hidden Markov Models" (arXiv:2602.10569)

Raw: `wiki/raw/pilot-wave-hidden-markov.pdf` (646 KB), extracted to `wiki/raw/pilot-wave-hidden-markov.txt` (1672 lines). Full paper read before writing.

New page: `pilot-wave-hidden-markov.md`. Covers: six contemporary views of the quantum state and their deficiencies; historical record showing all founders rejected wave-function realism; definition of hidden Markov models and seven hallmark characteristics of latent variables (abstraction, non-uniqueness, unobservability, non-spatiality, no backreaction, multivariateness, contingency); the generic HMM construction as a "parlor trick"; demonstration that the de Broglie-Bohm pilot wave satisfies all seven characteristics; Foldy-Wouthuysen gauge transformations (arbitrary time-dependent unitaries; Hamiltonian transforms as non-Abelian gauge connection; state vector is not gauge invariant); FW gauge freedom in de Broglie-Bohm (particle trajectories not gauge invariant; Deotto-Ghirardi ambiguity = FW gauge freedom); Strocchi-Heslot phase spaces (wave function has its own infinite-dimensional classical phase space; no observables can select a preferred canonical frame); interference as signature of non-Markovian process; Fourier epicycles analogy; connection to Barandes' ISP framework.

Index updated.

## [2026-08-06] lint | 17 pages checked, 3 issues found, 2 fixed

Pages checked: all 15 wiki pages + index + AGENTS. Issues: (1) `property-based-testing.md` missing from index — fixed; (2) stale `wiki/experiments/` directory with duplicate content — stubs replaced with redirect notices; (3) `wiki/experiments.md` status page missing — created. AGENTS.md updated with experiments convention (single source of truth rule + 5 maintenance rules). Index updated.

## [2026-08-06] ingest | Norsen — "Local Causality and Completeness: Bell vs. Jarrett" (arXiv:0808.2178)

New page: `norsen-bell-local-causality.md`. Key content: Bell's local causality requires *complete* λ; Jarrett decomposition only valid for incomplete λ; Norsen's rebuttal to Peaceful Coexistence. Propagated to: `bells-theorem-and-nonlocality.md` (new section on indivisibility loophole and completeness requirement). Index updated.

## [2026-08-06] ingest | Adler — "Why decoherence has not solved the measurement problem" (arXiv:quant-ph/0112095)

New page: `adler-decoherence-measurement.md`. Key content: proper vs. improper mixture; ISP escapes the critique via always-definite configurations. Propagated to: `stochastic-quantum-correspondence.md` (new section on proper/improper distinction). Index updated.

## [2026-08-06] ingest | Adlam & Barandes — "Against Many Worlds" (arXiv:2607.17086)

New page: `against-many-worlds.md`. Covers: structural trilemma on Born rule in MWI (axiomatic, deductive, inductive — all blocked); Deutsch-Wallace circularity; ISP as positive contrast. Propagated to: `quantum-interpretations.md` (MWI section updated with Adlam-Barandes result). Index updated.

## [2026-08-05] ingest | Barandes — "A Deflationary Account of Quantum Theory and its Implications for the Complex Numbers" (arXiv:2602.01043)

Raw: `wiki/raw/deflationary-account-qt.pdf` (487 KB), extracted to `wiki/raw/deflationary-account-qt.txt` (985 lines). Full paper read before writing.

New page: `deflationary-account-qt.md`. Covers: Markovian embeddings as the central technique; Strocchi-Heslot reformulation (Schrödinger equation = 2N classical harmonic oscillators; 2N-dim state space for N-dim Hilbert space); complex numbers derived from Hurwitz/Cayley-Dickson as unique 2D normed division algebra; pseudo-quaternions {1, i, iK} for time reversal; ISP axioms; stochastic-quantum correspondence (both directions); why ℂ is necessary (unistochastic ≠ orthostochastic for N > 2); the indivisible interpretation (configurations as ontology; wave functions = aether/Magritte's pipe; not ψ-ontic or ψ-epistemic; measurement problem absent).

Index updated.
