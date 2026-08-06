# W01 — The Preferred Basis Problem

| Field        | Value                                                                 |
|--------------|-----------------------------------------------------------------------|
| Severity     | 🟠 Serious (downgraded from 🔴 after research — Barandes has an answer, but it creates new tensions) |
| Stage        | VERIFY                                                                |
| Next action  | Decide if the "contextual/pragmatic basis" answer resolves or displaces the problem |
| Wiki pages   | stochastic-quantum-correspondence, deflationary-account-qt, barandes-indivisible-stochastic-processes |

---

## The Weakness (Original)

The transition matrix Γᵢⱼ = |Uᵢⱼ|² is entirely basis-dependent. The same
physical quantum system gives a completely different ISP in a different basis.
The wiki never explains which basis is the "physical" one — it just says you
"choose a preferred basis" as a first step.

---

## What We Found (Research Stage Complete)

Barandes has a consistent position across his papers. It is not that one basis
is metaphysically privileged — he explicitly argues the ISP is
**representation-independent**: no single basis is built into the fundamental
laws of nature.

**His answer to "which basis?":**

> "If the chosen orthonormal basis for the overall system's Hilbert space
> properly captures the measuring device's pointer variables, then, by
> construction, the dynamics of the overarching indivisible stochastic process
> will deliver the measuring device into its correct read-out configurations."
> — *A Deflationary Account* (2602.01043), §4

The physical basis is selected **contextually by the environment / measuring
apparatus** — essentially Zurek's pointer states, but adopted pragmatically
rather than derived from a separate decoherence principle.

In *Pilot-Wave Theories as Hidden Markov Models* (2602.10569), he uses the
Foldy-Wouthuysen / Deotto-Ghirardi ambiguity to show that Bohm's position-
privileged basis is not uniquely physical. Different canonical descriptions
yield different Bohmian trajectories — which is a refutation of Bohm but also
applies to ISPs in general.

**The early Minimal Modal Interpretation (1405.6755, 2014)** had a more specific
answer: the preferred basis is the eigenbasis of the reduced density matrix.
This was dropped in the ISP reformulation — the MMI answer has known problems
(instabilities when eigenvalues cross; Vermaas 1999).

---

## Is the Weakness Resolved?

**Not quite. The problem is displaced, not dissolved.**

Barandes' answer — "the basis is contextually determined by the environment /
pointer variables" — creates three new tensions:

### T1 — Representation-independence vs. definite configurations

Barandes claims: "systems have definite configurations in configuration spaces
at all times." But if the configuration space is determined contextually by
the environment, then **before** any environmental coupling, the system's
configuration space is undefined. An isolated system in a pure state has no
environment to select a pointer basis — so what is its configuration?

### T2 — Relational ontology via the back door

If configuration is environment-relative, the ontic realism claim softens
toward relational quantum mechanics: the system's "actual configuration"
is not an intrinsic property but relative to an environmental context. This
is legitimate, but it's a different claim than the one the wiki makes.

### T3 — Foldy-Wouthuysen applies to ISPs too

The Deotto-Ghirardi ambiguity Barandes uses against Bohm (different canonical
formulations → different physical trajectories) applies to ISPs equally.
Different equivalent Hamiltonians H and H' = VHV† give different unitaries in
a given basis, hence different ISPs. Barandes' response would be: that's fine,
they're all valid descriptions. But then what is the "actual" ISP of the system?

---

## Papers to Ingest

| Paper | Why needed | arXiv |
|-------|-----------|-------|
| Barandes (2026) "Pilot-Wave Theories as Hidden Markov Models" | His explicit treatment of basis-independence; Foldy-Wouthuysen argument | 2602.10569 |
| Barandes (2014) "The Minimal Modal Interpretation" | His earlier answer (reduced density matrix eigenbasis); compare with ISP answer | 1405.6755 |
| Zurek (2003) "Decoherence, einselection, and quantum origins of the classical" | Pointer states — the environmental selection mechanism Barandes implicitly invokes | Rev. Mod. Phys. 75, 715 |
| Vermaas (1999) *A Philosopher's Understanding of Quantum Mechanics* | The instability problems with the modal interpretation's reduced-density-matrix basis | book |
| Deotto & Ghirardi (1998) "Bohmian mechanics revisited" | The canonical ambiguity Barandes references | Found. Phys. 28, 1 |

---

## Revised Experiment Hypothesis

The basis-independence claim can be tested computationally:

> **Hypothesis A (representation-independence):** For the same physical
> quantum system (same Hamiltonian H), the two ISPs Γ¹ (computational basis)
> and Γ² (Hadamard-rotated basis) have different interference norms and
> different stationary distributions. Barandes claims both are valid
> descriptions. Show this explicitly and compute the magnitude of the difference.

> **Hypothesis B (isolated system gap):** For a closed quantum system with no
> environment (no decoherence), the ISP framework provides no principled way to
> select one of the valid bases. Construct a minimal example (2-level system,
> no environment) and show that different basis choices give qualitatively
> different physical pictures (e.g., one basis has high interference, one has
> low interference).

**New primitives needed:**
- `BasisChange(Gamma TransitionMatrix, V [][]complex128) TransitionMatrix`
  — recompute Γ under a unitary rotation V
- This requires extending the stochastic package to store the underlying
  unitary U, not just Γ (since Γ alone doesn't determine the new basis representation)

---

## Stage Log

- [x] RESEARCH_GAP: Found Barandes' answer — contextual/pragmatic basis selection; Pilot-Wave HMM paper (2602.10569)
- [ ] VERIFY: Ingest 2602.10569 and 1405.6755 into wiki; assess whether T1/T2/T3 tensions are addressed anywhere
- [ ] EXPERIMENT_DESIGN: Formalise Hypothesis A and B above
- [ ] EXPERIMENT_BUILD: Implement `BasisChange`; run both experiments
- [ ] ANALYSIS: Record results; update wiki; determine whether to downgrade to 🟡 or keep at 🟠

---

## Key Quote

> "The chosen orthonormal basis for the overall system's Hilbert space [must]
> properly capture the measuring device's pointer variables."
> — Barandes, *Deflationary Account* §4

This is the answer. The question is whether it's sufficient for systems with no
measuring device attached.
