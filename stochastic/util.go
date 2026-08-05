package stochastic

import (
	"sort"

	"gonum.org/v1/gonum/mat"
)

// submatrix extracts the submatrix of m at the given row and column indices.
func submatrix(m *mat.Dense, rows, cols []int) *mat.Dense {
	out := mat.NewDense(len(rows), len(cols), nil)
	for i, r := range rows {
		for j, c := range cols {
			out.Set(i, j, m.At(r, c))
		}
	}
	return out
}

// complementIndices returns the sorted complement of subset in {0, …, n-1}.
// subset need not be sorted.
func complementIndices(n int, subset []int) []int {
	inSubset := make(map[int]bool, len(subset))
	for _, s := range subset {
		inSubset[s] = true
	}
	out := make([]int, 0, n-len(subset))
	for i := 0; i < n; i++ {
		if !inSubset[i] {
			out = append(out, i)
		}
	}
	return out
}

// sortedUnique returns a sorted copy of s with duplicates removed.
func sortedUnique(s []int) []int {
	seen := make(map[int]bool, len(s))
	out := make([]int, 0, len(s))
	for _, v := range s {
		if !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	sort.Ints(out)
	return out
}
