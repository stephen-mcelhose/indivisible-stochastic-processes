---
title: "Norsen: Local Causality and Completeness — Bell vs. Jarrett"
tags: [bell-theorem, local-causality, completeness, jarrett, nonlocality, hidden-variables, parameter-independence, outcome-independence, loopholes]
sources: [https://arxiv.org/pdf/0808.2178]
updated: 2026-08-06
---

# Norsen: Local Causality and Completeness — Bell vs. Jarrett

Norsen (2008, arXiv:0808.2178) defends Bell's original reading of his theorem against the
"Peaceful Coexistence" interpretation popularised by Jarrett (1984). The paper is essential
for evaluating whether Barandes' indivisibility loophole ([[Bell's Theorem and Nonlocality]])
constitutes a genuine escape from Bell's framework.

---

## Bell's Local Causality Condition

Bell's condition is not simply "no faster-than-light signalling." It is a precise statement
about complete causal shielding:

> A theory is **locally causal** if, given a *complete* specification λ of all beables in
> the spacetime region that shields region 1 from region 2's past light cone, the outcome
> at region 1 is statistically independent of any beable in region 2:
>
> P(b₁ | B₃, b₂) = P(b₁ | B₃)

The word **complete** is load-bearing. λ must specify everything causally relevant to the
local outcome — not just some summary of the past, but the full specification of all
physical variables in the shielding region.

This translates, for a pair of distant measurement events with outcomes A, B, settings
x, y, and hidden state λ, to the familiar factorisation:

```
P(A, B | x, y, λ) = P(A | x, λ) · P(B | y, λ)
```

---

## The Jarrett Decomposition

Jarrett (1984) showed this factorisation is mathematically equivalent to the conjunction of:

**Parameter Independence (PI):**
```
P(A | x, y, λ) = P(A | x, λ)
P(B | x, y, λ) = P(B | y, λ)
```
Alice's outcome is independent of Bob's *setting*, and vice versa. A violation here
allows superluminal signalling (Bob could change Alice's statistics by changing his setting).

**Outcome Independence (OI):**
```
P(A | x, y, B, λ) = P(A | x, y, λ)
P(B | x, y, A, λ) = P(B | x, y, λ)
```
Alice's outcome is independent of Bob's *outcome*, given λ. Jarrett argued: a violation
here doesn't enable superluminal signalling (since Alice can't control Bob's outcomes), so
it merely signals that λ is *incomplete* — Bob's outcome provides additional information
that λ failed to capture.

**Jarrett's conclusion:** quantum mechanics violates OI but not PI, so it is only
"incomplete," not "nonlocal." We can have Peaceful Coexistence with special relativity.

---

## Norsen's Rebuttal

Norsen's central move: **completeness is not optional**. Bell's condition requires λ to be
a *complete* specification. If λ is incomplete, you are not testing Bell's local causality —
you are testing something weaker. The Jarrett decomposition only makes sense for complete λ.

Once λ is complete:
- Violating OI cannot be blamed on missing information — there is no missing information.
- Violating OI with complete λ means that Bob's outcome exerts a direct, irreducible causal
  influence on Alice's outcome across a spacelike separation.
- This IS nonlocality — not mere incompleteness.

**The EPR step:** Norsen defends Bell's two-part argument structure:
1. Locality + quantum perfect correlations → hidden variables (EPR step)
2. Hidden variables + locality → Bell inequalities (Bell step)
3. Experiments violate Bell inequalities → locality is false

"Realism" and "hidden variables" are not independent assumptions — they follow from
locality alone, via the EPR argument. Abandoning realism does not save locality.

---

## Implications for Barandes' Indivisibility Loophole

[[Bell's Theorem and Nonlocality|Barandes' loophole claim]] is that the LHV factorisation
is secretly a *divisibility* assumption. Norsen's analysis sharpens this considerably:

**Barandes' strongest reading:** Bell's local causality requires that λ (the state at time
t' in the shielding region) *completely* specifies all causally relevant beables. For a
genuinely **indivisible** stochastic process, no single-time state λ can be complete — the
transition matrix Γ(t←t₀) is not factorisable through intermediate times, so the future
correlations depend irreducibly on the full history, not just the state at t'. Therefore
no single λ constitutes a complete shielding specification in Bell's sense, and Bell's
condition cannot be applied.

**Norsen's likely response:** Bell's completeness condition doesn't require the state to be
Markovian. λ could be the *full history* of the process up to t'. If such a complete
historical λ exists — even for an indivisible process — Bell's argument would go through,
and the loophole would close.

**The key unresolved question for experiment W03:** Does the ISP framework admit a
complete historical specification λ that factors Alice's and Bob's future correlations?
Or does the indivisibility ensure that no such specification exists, even in principle?
If the latter, the loophole is genuine. If the former, it is not.

**Norsen's no-signalling point:** both Jarrett's PI and Norsen's OI are required for
Barandes' "improved causal locality criterion" ([[New Prospects for a Causally Local
Formulation of Quantum Theory]]). The ISP framework satisfies PI (no signalling via
settings) — this follows from the tensor factorisation of the evolution operator. But
whether it satisfies something analogous to OI with a complete specification is the open
question.

---

## Key Points

- Bell's local causality requires a *complete* specification λ of the shielding region.
- Jarrett's decomposition (PI + OI) is only valid when λ is allowed to be incomplete.
- With complete λ, violating OI = genuine nonlocality, not mere incompleteness.
- Norsen defends: Bell's theorem is purely about locality; realism is derived from locality
  via EPR, not assumed independently.
- For Barandes: the indivisibility loophole amounts to claiming that no single-time (or
  even multi-time?) λ constitutes a *complete* specification for an indivisible process.
  This needs to be stated and defended as a precise theorem, not just an analogy.

---

## Sources

- Norsen, T. (2009). "Local Causality and Completeness: Bell vs. Jarrett." *Foundations
  of Physics* 39, 273. arXiv:0808.2178. https://arxiv.org/pdf/0808.2178
- Bell, J.S. (1975). "The Theory of Local Beables." CERN preprint TH-2053.
- Jarrett, J. (1984). "On the Physical Significance of the Locality Conditions in the
  Bell Arguments." *Noûs* 18, 569.
