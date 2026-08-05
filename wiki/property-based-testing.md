---
title: Property-Based Testing
tags: [testing, software, go, rapid, quickcheck, mathematics]
sources: []
updated: 2026-08-05
---

# Property-Based Testing

Property-based testing (PBT) is a testing methodology in which the programmer
specifies *mathematical properties* that must hold for all valid inputs, and a
framework generates random inputs automatically to try to falsify them.

It is particularly natural for mathematical code — stochastic matrices, probability
distributions, linear operators — where the correctness criteria are algebraic laws
that hold universally, not just for a handful of chosen examples.

## How it works

The core loop is:

1. **Specify a property**: a logical statement that must hold for every valid input.
2. **Generate random inputs**: the framework draws typed values from a generator.
3. **Check the property**: if it fails, record the counterexample.
4. **Shrink**: automatically reduce the counterexample to the smallest input that
   still falsifies the property.
5. **Report**: show the minimal counterexample with a clear failure message.

A property test in Go using [[Rapid]] looks like:

```go
rapid.Check(t, func(t *rapid.T) {
    n  := rapid.IntRange(2, 5).Draw(t, "n")
    Γ  := genColStochasticMatrix(t, n)
    p  := genProbDist(t, n)
    q, _ := Γ.Evolve(p)
    // Property: Γ·p must always be a valid probability distribution.
    if !q.IsValid(1e-9) {
        t.Fatal("Evolve broke validity")
    }
})
```

## Contrast with example-based testing

| Aspect                | Example-based tests               | Property-based tests                     |
|-----------------------|-----------------------------------|------------------------------------------|
| Input coverage        | Only what the programmer chose    | Full type space (up to budget)           |
| Discovery             | Known bugs                        | Unknown bugs, edge cases                 |
| Failure messages      | Concrete failing value            | Minimised counterexample via shrinking   |
| Mathematical fit      | Good for specific formulas        | Natural for universal algebraic laws     |
| Effort                | Low per test, scales poorly       | Higher upfront, discovers more           |

## Contrast with Go native fuzzing

Go 1.18 added native fuzzing (`testing.F`). It is a **byte-level mutation fuzzer**:
it mutates raw `[]byte` inputs to maximise code coverage, making it ideal for
parsers and decoders that consume unstructured bytes.

Property-based testing with rapid generates **typed, structured values** directly.
For stochastic matrices this is essential: a column-stochastic matrix is not an
arbitrary byte sequence — it has the algebraic constraint that every column sums
to 1. Generating valid matrices directly lets us test properties *about* stochastic
matrices rather than spending most draws on structurally invalid inputs.

The two are complementary:

- rapid: algebraic laws for mathematical objects (what we use here)
- native fuzzing: robustness of serialisers, parsers, binary protocols

## Properties we test

For the `stochastic` package:

| Property                          | Law                                                               |
|-----------------------------------|-------------------------------------------------------------------|
| Evolve preserves ProbDist         | $\Gamma \cdot p \geq 0$ and $\sum_i (\Gamma p)_i = 1$           |
| Compose is column-stochastic      | Product of column-stochastic matrices is column-stochastic        |
| Compose is associative            | $(A \cdot B) \cdot C = A \cdot (B \cdot C)$                      |
| Stationary is a fixed point       | $\Gamma \cdot \pi = \pi$ after power-iteration convergence        |
| Trace of full set is identity     | $\Gamma_{\{0,\ldots,N-1\}} = \Gamma$                             |
| Trace is column-stochastic        | Schur complement $a + b(I-c)^{-1}d$ is column-stochastic         |
| TensorProduct is column-stochastic | $\Gamma^A \otimes \Gamma^B$ is column-stochastic                 |
| FactorA/B roundtrip               | $\text{FactorA}(\Gamma^A \otimes \Gamma^B) = \Gamma^A$ exactly   |
| TensorProduct is separable        | IsSeparable returns true for all Kronecker products               |
| Marginals are valid ProbDists     | $\sum_{i_A} p^A_{i_A} = 1$, entries non-negative                  |

## Rapid

**rapid** (`pgregory.net/rapid`) is the Go property-based testing library used in
this project.  Its key features:

- Typed generators (`rapid.IntRange`, `rapid.Float64Range`, custom generators)
- Automatic shrinking of counterexamples
- Integrates with `go test` — no separate runner needed
- Seeded, deterministic replay of failing cases

### Generators for stochastic objects

```go
// genColStochasticMatrix draws a random n×n column-stochastic matrix
// by generating positive weights per column and normalising.
func genColStochasticMatrix(t *rapid.T, n int) stochastic.TransitionMatrix { … }

// genErgodic mixes a random matrix with the uniform kernel to guarantee
// irreducibility and aperiodicity, which is needed for Stationary to converge.
func genErgodic(t *rapid.T, n int, alpha float64) stochastic.TransitionMatrix { … }

// genNonEmptyProperSubset generates a random proper subset via bitmask,
// avoiding the empty set and full set — both of which make Trace trivial.
func genNonEmptyProperSubset(t *rapid.T, n int) []int { … }
```

The bitmask approach for subsets is cleaner than drawing indices one by one:
for state space of size $n \in [3,6]$, draw `mask` from $[1, 2^n - 2]$ and
collect bit positions. This avoids duplicates automatically.

## Sources

- pgregory.net/rapid — https://pkg.go.dev/pgregory.net/rapid
- Claessen, K. & Hughes, J. (2000). *QuickCheck: A lightweight tool for random
  testing of Haskell programs.* ICFP.
- Go fuzzing documentation — https://go.dev/doc/security/fuzz
