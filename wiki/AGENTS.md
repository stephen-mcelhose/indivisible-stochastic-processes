# Wiki Schema

This wiki is maintained by an LLM using the llm-wiki skill,
following the Karpathy pattern.

## Domain

A personal knowledge base centred on **indivisible stochastic processes and the
foundations of quantum mechanics**. The wiki covers classical probability theory,
stochastic matrix algebra, quantum formalism, quantum interpretations, and the
Barandes programme of reformulating quantum mechanics as an indivisible classical
stochastic process. Adjacent topics (information theory, open quantum systems,
quantum computing) are in scope when they illuminate the core themes.

## Suggested sections (seed topics — expand as sources are ingested)

| Section                          | Topics                                                                                                  |
|----------------------------------|---------------------------------------------------------------------------------------------------------|
| Classical Probability            | Kolmogorov axioms, conditional probability, joint distributions, sigma-algebras                         |
| Stochastic Processes             | Markov property, Chapman-Kolmogorov equation, temporal divisibility, indivisibility                     |
| Stochastic Matrix Algebra        | Row-stochastic matrices, transition matrices, spectral theory, stationary distributions, ergodicity     |
| Quantum Mechanics Formalism      | Hilbert spaces, unitaries, Born rule, density matrices, observables, tensor products                    |
| Quantum Foundations              | Measurement problem, wave-function collapse, decoherence, consistent histories                          |
| Quantum Interpretations          | Copenhagen, Many-Worlds, Bohmian mechanics, relational QM, Barandes indivisible-process interpretation |
| Bell's Theorem & Nonlocality     | Bell inequalities, hidden variables, loopholes, CHSH, GHZ, contextuality                               |
| Open Quantum Systems             | Lindblad equation, quantum channels, CP maps, divisibility of quantum dynamical maps                    |
| Quantum Information              | Qubits, entanglement, quantum entropy, quantum error correction, quantum computing basics               |
| Information Theory               | Shannon entropy, mutual information, Fisher information, thermodynamic entropy                          |
| Mathematical Physics Connections | Path integrals, phase space, Wigner function, quasiprobabilities, symplectic geometry                   |

## Conventions

- **Page slugs**: `kebab-case.md` (e.g., `temporal-divisibility.md`)
- **Frontmatter**: every page must have `title`, `tags`, `sources`, `updated`
- **Cross-references**: `[[Page Slug]]` wikilinks (never relative paths) — *except* experiment links (see below)
- **Sources section**: every page ends with `## Sources` listing raw inputs
- **Dates**: `date -u +%Y-%m-%d` at execution time

## Experiments

The `experiments/` directory (at the repo root, **not** inside `wiki/`) contains an adversarial
research programme probing weaknesses in the Barandes ISP programme.

**Single source of truth:** `experiments/wXX-name/README.md` — hypothesis, stage log, papers to
ingest, code primitives needed. **Never duplicate this content in the wiki.**

**Wiki integration:** `wiki/experiments.md` is a lightweight status mirror: one row per experiment
(ID, severity, stage, wiki pages under test). Link to experiments using relative paths
`[W03](../experiments/w03-bell-loophole/)` — these are out-of-wiki links and do not use `[[wikilinks]]`.

**Maintenance rules (apply during every ingest, query, and lint):**

1. **New experiment created** → add one row to `wiki/experiments.md` status table; no other wiki changes.
2. **Experiment stage advances** → update the Stage column in `wiki/experiments.md` only.
3. **Paper ingested because of an experiment** → note in the experiment README stage log; the wiki page handles the knowledge.
4. **Experiment produces findings** → treat findings as a new source; run `ingest` normally; propagate to wiki pages listed in the experiment's row; update Stage to **RESOLVED** in `wiki/experiments.md`.
5. **Lint check** → verify every row in `wiki/experiments.md` has a corresponding directory in `experiments/`; verify Stage values are current.

## Raw sources

Raw source files live in `wiki/raw/`. The LLM reads them but never writes to them.
External URLs (arXiv PDFs, blog posts) are also valid raw sources — cite the URL directly.

## Operations

Run these via the `llm-wiki` skill:

- `ingest <source>` — read a new source, write a summary page, propagate to related pages
- `query <question>` — synthesize an answer from wiki pages, optionally write back
- `lint` — audit for orphans, contradictions, stale claims, missing links
