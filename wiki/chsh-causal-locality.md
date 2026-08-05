---
title: "The CHSH Game, Tsirelson's Bound, and Causal Locality"
tags: [chsh, tsirelson-bound, bell-inequality, causal-locality, unistochastic, stochastic-quantum, indivisibility, no-signaling, pr-boxes, interference, division-events, decoherence, non-markovian, entanglement]
sources: [https://arxiv.org/pdf/2512.18105]
updated: 2026-08-05
---

# The CHSH Game, Tsirelson's Bound, and Causal Locality

Barandes, Hasan, and Kagan (2025, arXiv:2512.18105) reformulate the **CHSH game** in terms of
indivisible stochastic processes and prove a novel derivation of **Tsirelson's bound**: the
postulates defining causally local, indivisible stochastic processes are precisely strong enough
to allow violations of the Bell inequality up to, but not beyond, the quantum maximum of
⟨score⟩ ≤ 1/√2 (win probability ≤ (1+√2)/(2√2) ≈ 85.4%).

This paper builds directly on the framework of
[[The Stochastic-Quantum Correspondence]] (arXiv:2302.10778) and
[[New Prospects for a Causally Local Formulation of Quantum Theory]] (arXiv:2402.16935).
For background on Bell inequalities, see [[Bell's Theorem and Nonlocality]].

## The CHSH game

In the CHSH game (a formulation of the CHSH inequality as a coordination game):
- **Charlie** prepares a pair of particles Q and R and sends Q to **Alice** and R to **Bob**.
- Alice and Bob cannot communicate once a round begins.
- Each generates a random bit (x for Alice, y for Bob).
- Each sends Charlie two bits: their random bit and a "discretionary" bit (q for Alice, r for Bob).
- **Win condition**: q ⊕ r = x · y (i.e., q and r must add modulo 2 to the product of the random bits).

Classical strategies (with shared-bit resources) are limited to winning **at most 75%** of rounds.
If Alice and Bob share a suitably entangled pair of qubits and implement optimal quantum
measurements, they can win **cos²(π/8) ≈ 85.4%** of rounds.

**Tsirelson's bound** (Cirel'son 1980): No theory gives an expected score exceeding 1/√2, i.e.
winning more than (1+√2)/(2√2) ≈ 85.4% of rounds.

**Popescu-Rohrlich (PR) boxes** (1994): Assuming only no-signaling (not full quantum theory),
strategies exist that win **100%** of rounds. So no-signaling alone does not explain why
Tsirelson's bound is respected. What additional physical principle selects the quantum maximum?

## The three postulates

The paper proposes that the following three postulates precisely characterise the accessible range:

1. **Configuration existence**: A physical system's configurations form a set; the system is in
   one configuration at any instant. The configuration set of a composite system is the Cartesian
   product of subsystem configuration sets.

2. **Stochastic time-directed dynamics**: The laws governing evolution are time-directed
   conditional probabilities p(i, t | j, t₀) relating probabilities at conditioning time t₀ to
   probabilities at target time t. Dynamics are generically non-Markovian. Subsystems are governed
   by marginal distributions derived from parent system laws.

3. **Causal locality**: Physical influences described by stochastic dynamics cannot propagate
   faster than light. The stochastic dynamics of a localized system during a time interval cannot
   be conditionally dependent on any system beyond the range of light-like signals during that
   interval.

Postulates 1 and 2 alone (from [[The Stochastic-Quantum Theorem]]) are sufficient to describe all
known physical systems including quantum systems. Postulate 3 (from [[New Prospects for a
Causally Local Formulation of Quantum Theory]]) adds causal locality. Together, they give a
framework that yields precisely the quantum maximum for CHSH correlations.

## Causal independence and causal locality — formal definitions

For two systems Q and R, **R does not causally influence Q** during [t₀, t] iff:

```
p(qₜ | q₀, r₀) = p(qₜ | q₀)       (eq. 22)
```

where p(qₜ | q₀, r₀) is derived by marginalising the joint conditional distribution
p(qₜ, rₜ | q₀, r₀) over rₜ.

**Q and R are causally independent** iff both:

```
p(qₜ | q₀, r₀) = p(qₜ | q₀)
p(rₜ | q₀, r₀) = p(rₜ | r₀)       (eqs. 23, 24)
```

Note this is **weaker than factorisation** of the transition matrix (ΓQR ≠ ΓQ ⊗ ΓR in general);
factorisation implies causal independence but not vice versa. Factorisation = non-interaction;
causal independence = no causal influence. Interaction is a special case of causal influence.

**Spatially separated systems** Q and R form a causally local system if they are causally
independent when c·(t − t₀) is shorter than their separation distance.

## Stochastic description of one round of the CHSH game

The paper maps each round of the CHSH game onto a causal spacetime diagram:

- **t₀**: Division event initiating the round. Charlie has Q and R in initial configurations q₀, r₀.
- **t₀ → t₁**: Charlie implements preparation instructions. At t₁, his configuration includes
  information about the preparation state Ψ of QR (which may involve an indivisible process that
  entangles Q and R — in which case Ψ is correlated with an indivisible process, not a
  configuration pair).
- **t₁ → t₂**: Charlie sends Q to Alice, R to Bob. They arrive at t₂.
- **t₂**: Alice generates random bit x, Bob generates random bit y. Their configurations: a₂(x), b₂(y).
- **t₂ → t₃**: Alice applies local operation on Q (depending on x), Bob applies local operation
  on R (depending on y). These operations are described by unistochastic processes.
- **t₃**: Alice measures q, Bob measures r. These are Alice's and Bob's discretionary bits.
- **t₃ → t₄**: Alice and Bob communicate (q, x) and (r, y) to Charlie, who tallies the score.

**Alice and Bob are spacelike-separated** throughout t₂ → t₃. **Causal locality** then implies:
- Configuration q cannot depend on random bit y (outside Alice's future light cone).
- Configuration r cannot depend on random bit x (outside Bob's future light cone).
- Both q and r can depend on preparation Ψ (in both of their causal pasts).

Formally:

```
pxy(q | Ψ) ≡ px(q | Ψ) = p(q; t | a₂(x), c₁(Ψ))       (eq. 26)
pxy(r | Ψ) ≡ py(r | Ψ) = p(r; t | b₂(y), c₁(Ψ))       (eq. 27)
```

## Proof of Tsirelson's bound

With Alice and Bob spacelike-separated during t₂ → t₃, causal locality requires that their joint
local operation tensor-factorises:

```
(AB)xy = Ax ⊗ By       (causal locality requirement)
```

where Ax is Alice's local unitary (depending on x) and By is Bob's local unitary (depending on y).

Using the stochastic-quantum dictionary (Γᵢⱼ = |Uᵢⱼ|²):

```
pxy(q, r | Ψ) = ⟨Ψ | A†x Pq Ax ⊗ By† Pr By | Ψ⟩       (eq. 30)
```

where Pq = |q⟩⟨q|, Pr = |r⟩⟨r| are rank-one projectors.

Defining Hermitian operators:

```
Aqx ≡ A†x Pq Ax ⊗ I
Byr ≡ I ⊗ By† Pr By
```

and the CHSH operator C ≡ A₀(B₀ + B₁) + A₁(B₀ − B₁) (where Ax ≡ Ax0 − Ax1, By ≡ By0 − By1),
the expected score is:

```
⟨score⟩ = (1/4) ⟨Ψ | C | Ψ⟩
```

The standard Tsirelson bound ⟨C⟩ ≤ 2√2 then immediately gives:

```
⟨score⟩ ≤ 1/√2       ↔       Pwin ≤ (1 + √2)/(2√2) ≈ 85.4%
```

This is exactly Tsirelson's bound. The proof uses only:
1. The stochastic-quantum correspondence (Γᵢⱼ = |Uᵢⱼ|²).
2. Causal locality (the joint operation factorises as Ax ⊗ By).
3. Properties of the trace and unitarity.

**No explicit use of Hilbert-space quantum mechanics** is required as a starting assumption; it
emerges from the stochastic-quantum correspondence.

## Why no-signaling is weaker than causal locality

The **no-signaling principle** states that marginal probabilities for Alice's outcome q do not
depend on Bob's measurement setting y, and vice versa. This is a constraint on the descriptive
joint probability P(q, r | x, y) but does not require any underlying stochastic picture.

PR boxes satisfy no-signaling (Alice's marginal doesn't depend on y) but exceed Tsirelson's bound
(they can win 100%). They are **ruled out** by causal locality in the sense of this paper:
a causally local indivisible stochastic process cannot generate PR-box statistics.

| Principle             | Constraint on          | Allows win probability up to |
|-----------------------|------------------------|------------------------------|
| No restriction        | Nothing                | 100% (any distribution)      |
| No-signaling          | Marginal probabilities | 100% (PR boxes achieve this) |
| Causal locality (ISP) | Underlying stochastic laws | (1+√2)/(2√2) ≈ 85.4%   |
| Bell's theorem        | Local hidden variables | 75%                          |

Causal locality in the indivisible stochastic sense thus **threads a needle**: it allows
quantum-strength correlations (exceeding Bell) while forbidding super-quantum correlations
(exceeding Tsirelson).

## Interference as quantified discrepancy

The paper articulates a precise stochastic interpretation of interference. For a unistochastic
system Q with initial time t₀ and an intermediate fictitious division time t′:

```
Γ(t ← t₀) = Γ(t ← t′)Γ(t′ ← t₀) + qCor(t ← t′ ← t₀)       (eq. 20)
```

where the **quantum correlation matrix** qCor(t ← t′ ← t₀) captures the discrepancy between:
- The actual indivisible unistochastic evolution from t₀ to t.
- The fictitious divisible (Markovian-approximated) evolution through t′.

This term is **quantum interference** in the configuration basis. Interference effects are therefore
exactly the deviation of an indivisible stochastic process from any Markovian approximation.

## Division events and decoherence

The paper introduces "division channels" as the quantum-mechanical description of division events:

- A **division event** at time tᵢ ∈ T_div is modelled by a **dephasing channel** Dᵢ that removes
  off-diagonal (coherence) terms from the density matrix in the configuration basis.
- Division events = environmental decoherence (exact or approximate).
- After a division event, the process becomes divisible again from tᵢ; i.e., further evolution
  from tᵢ can be composed with the pre-tᵢ evolution.

## Memory, non-Markovian subsystems, and effective conditioning times

For composite systems A = SM (with subsystem S and memory M that retains configurations
s₀, s₁, … at division times of A):

- The full system A has division events at times t₀, t₁, …, tₙ ∈ T_div^A.
- The marginalised dynamics of S alone are **non-Markovian**: the conditional probability
  p(st | sn, …, s₁, s₀) depends on all past configurations at all division times.
- Division times of A do not reduce to division times for S alone, because S alone lacks the
  Markov-like property at those times. They are instead called **effective conditioning times**
  for S.
- The quantum-comb or process-tensor formalism (Chiribella et al.; Milz et al.) provides the
  quantum description of such multi-time non-Markovian conditional distributions.

## Key results and implications

- **Novel derivation of Tsirelson's bound**: From three postulates (configurations, stochastic
  time-directed laws, causal locality) → the CHSH win probability cannot exceed (1+√2)/(2√2).
- **PR boxes are ruled out**: Super-quantum no-signaling models (PR boxes) cannot be modelled as
  causally local indivisible stochastic processes.
- **Causal locality is stronger than no-signaling**: No-signaling allows PR boxes; causal locality
  does not. The quantum maximum is exactly what causally local indivisible stochastic processes can
  achieve.
- **Interference = discrepancy**: Quantum interference is precisely quantified as the matrix
  qCor(t ← t′ ← t₀) measuring the deviation of an indivisible process from any Markovian
  approximation.
- **Division events = dephasing channels**: Environmental decoherence events = division times;
  dephasing channels in the configuration basis implement division events mathematically.
- **Beyond Tsirelson implies non-locality**: Any theory exceeding Tsirelson's bound must either
  violate causal locality (manifestly non-local dynamical laws) or use laws not expressible as
  unistochastic processes.

## Key points

- Causally local indivisible stochastic processes = precisely the systems that can violate Bell
  inequalities up to Tsirelson's bound, but no further.
- The proof is clean: causal locality → Ax ⊗ By factorisation → quantum expectation values →
  standard Tsirelson argument.
- No-signaling is insufficient to derive Tsirelson's bound; causal locality (as defined in the
  unistochastic framework) is required.
- Interference effects = qCor(t ← t′ ← t₀) = discrepancy between indivisible and
  Markovian-approximated evolution.
- Division events are modelled as dephasing channels in the configuration basis (decoherence).
- Memory subsystems inherit non-Markovian conditional probabilities from their parent system's
  division events (effective conditioning times).
- PR boxes are incompatible with causally local indivisible stochastic processes.

## Sources

- Barandes, J.A., Hasan, M., Kagan, D. (2025). "The CHSH Game, Tsirelson's Bound, and Causal Locality." arXiv:2512.18105. https://arxiv.org/pdf/2512.18105
- raw: wiki/raw/chsh-causal-locality.pdf
