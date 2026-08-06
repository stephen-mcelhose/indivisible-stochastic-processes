# W03 — The Bell Loophole Claim Needs a Precise Proof

| Field        | Value                                                                           |
|--------------|---------------------------------------------------------------------------------|
| Severity     | 🔴 Potentially fatal (survives research — the claim is still unproven as a formal theorem) |
| Stage        | VERIFY                                                                          |
| Next action  | Assess whether Barandes proves, anywhere, that no complete historical λ factors the ISP's joint correlations |
| Wiki pages   | bells-theorem-and-nonlocality, norsen-bell-local-causality, causally-local-quantum-theory, chsh-causal-locality |

---

## The Weakness (Original)

The claim that Bell's LHV factorisation P(a,b|x,y) = ∫ P(a|x,λ)P(b|y,λ)dP(λ) "is the
divisibility condition in disguise" is asserted in the wiki but never proved. In Bell's
formulation, λ is the hidden state at source emission — not an intermediate time state.
The connection between the two is an analogy, not a theorem.

---

## What We Found (Research Stage Complete)

**Norsen sharpens the question considerably.** From [[Norsen: Local Causality and
Completeness — Bell vs. Jarrett]] (arXiv:0808.2178):

Bell's local causality condition requires that λ provide a **complete** specification of
all beables in the shielding region. Given completeness, the factorisation:

```
P(A, B | x, y, λ) = P(A | x, λ) · P(B | y, λ)
```

is a necessary condition for local causality — not an additional assumption.

**This sharpens Barandes' indivisibility loophole:**

The loophole's content, stated precisely: *For a genuinely indivisible stochastic process,
no single-time specification λ(t') of the shielding region constitutes a complete
specification of the beables relevant to future correlations. Future correlations depend
irreducibly on the full history of the process — not just the state at t'. Therefore
Bell's completeness condition cannot be met by any single-time λ, and Bell's factorisation
condition does not apply.*

**Norsen's likely counter:**
Bell's completeness condition does not require λ to be a single-time state. λ can be any
set of variables that completely specifies the shielding region. For an indivisible process,
one could in principle take λ = {full history of the process up to t'}. If such a historical
λ exists and factors the joint correlation, Bell's argument goes through.

**The unresolved question:** Does the ISP framework admit ANY complete specification λ
(single-time or historical) that factors the Alice-Bob joint correlation? Or does
indivisibility mean no such factorisation exists, even in principle?

---

## Barandes' Position (from the raw papers)

From `causally-local-quantum-theory.txt` (arXiv:2402.16935), §V:

> "The local interaction [at t'] is the common cause of the correlations between Q and R,
> [but] is not the sort of 'variable' that can be plugged into the standard LHV framework."

This suggests Barandes is aware that the local interaction at t' is *not* a valid Bell λ.
But the paper does not prove this as a theorem — it asserts it as a conceptual point.

From `chsh-causal-locality.txt` (arXiv:2512.18105): the CHSH proof shows that causally
local ISPs reproduce exactly the quantum predictions (Tsirelson bound). This means ISPs
reach the quantum maximum — which LHV models cannot reach. But this only proves ISPs are
empirically equivalent to QM, not that they provide a local realist explanation that's
distinct from QM.

---

## The Core Open Question

**Is the indivisibility loophole:**
(a) A genuine logical loophole — ISPs can be locally causal AND reproduce quantum predictions,
    because no Bell-valid λ exists for an indivisible process
**or**
(b) Just a redescription of quantum mechanics in stochastic process language — the ISP is
    locally causal in the same way QM is (no-signalling), and "indivisibility" is the ISP
    word for quantum nonlocality?

If (a): this is a genuine advance — a locally causal theory that reproduces QM.
If (b): the framework is valuable but the "local realism" claim is misleading.

---

## Papers to Ingest

| Paper | Why needed | Reference |
|-------|-----------|-----------|
| Norsen (2006) "Bell Locality and the Nonlocal Character of Nature" | The strongest case that Bell = locality only; abandoning realism doesn't help | arXiv:quant-ph/0601205 |
| Norsen (2007) "Against Realism" | Realism follows from locality via EPR — can't abandon realism to save locality | arXiv:quant-ph/0607057 |
| Wood & Spekkens (2015) "The lesson of causal discovery algorithms for quantum correlations" | Causal model framework for Bell; most directly applicable to ISPs | NJP 17, 033002; arXiv:1208.4119 |
| Maudlin (2014) *Quantum Non-Locality and Relativity* 3rd ed. | Clearest statement of what Bell actually proves; good complement to Norsen | book |

---

## Experiment Hypothesis

The key computational question is whether there exists a classical hidden variable λ
that factors the joint ISP correlations, even using the full history.

> **Hypothesis:** For a 2-qubit entangled ISP (e.g., Bell state), there exists no
> probability distribution P(λ) and marginal functions P(A|x,λ), P(B|y,λ) such that
> P(A,B|x,y) = ∫ P(A|x,λ)P(B|y,λ)dP(λ) for all settings x, y and outcomes A, B.
>
> This is just Bell's theorem applied to ISPs — and it should hold, because ISPs reproduce
> quantum predictions. The interesting question is: WHERE does the proof fail for ISPs?
> Which assumption of Bell's theorem does the ISP framework reject, and can we show this
> computationally?

**Computational setup:**
- Take a 2-qubit ISP in the Bell state (or near it).
- Compute the CHSH value: S = |E(a,b) - E(a,b') + E(a',b) + E(a',b')|.
- Show S > 2 (Bell inequality violated) and S ≤ 2√2 (Tsirelson bound respected).
- For each violation, identify: which assumption of Norsen's Bell derivation fails?
  Is it completeness? Outcome independence? Something else?

**New primitives needed:**
- `BellCorrelator(Γ_joint TransitionMatrix, x, y int) float64` — compute E(x,y) from joint ISP
- `CHSHValue(Γ_joint, settings) float64` — compute S from a joint ISP and four settings

---

## Stage Log

- [x] RESEARCH_GAP: Ingested Norsen (0808.2178); identified completeness as the key requirement
- [ ] VERIFY: Search Barandes' papers for a formal proof that no Bell-valid λ exists for indivisible processes; assess whether (a) or (b) above is correct
- [ ] EXPERIMENT_DESIGN: Formalise the computational Bell test on ISPs; identify which Bell assumption fails
- [ ] EXPERIMENT_BUILD: Implement `BellCorrelator`; run Bell test
- [ ] ANALYSIS: Record results; update wiki; determine whether loophole is genuine or a redescription

---

## Key Quote from Norsen

> "A violation of 'Outcome Independence' with a *complete* specification λ cannot be blamed
> on incomplete state descriptions. It represents a genuine, instantaneous, superluminal
> causal influence."
> — Norsen (2008), arXiv:0808.2178

For Barandes to maintain local causality, he must show that no complete λ exists — not
just that the single-time source state is incomplete.
