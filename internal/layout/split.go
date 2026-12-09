package layout

import "sort"

// SplitSizes divides total using weights. Non-positive weights count as 1.
// Remainders go to the largest leftover, then earlier panels. Each slot is
// at least 1 when total >= len(weights). Equal weights match an even split.
func SplitSizes(total int, weights []int) []int {
	n := len(weights)
	if n <= 0 {
		return nil
	}
	if total < 0 {
		total = 0
	}
	w := make([]int, n)
	sum := 0
	for i, v := range weights {
		if v <= 0 {
			v = 1
		}
		w[i] = v
		sum += v
	}
	out := make([]int, n)
	if sum == 0 {
		return out
	}
	used := 0
	type frac struct {
		i, rem int
	}
	left := make([]frac, n)
	for i := 0; i < n; i++ {
		raw := total * w[i]
		out[i] = raw / sum
		left[i] = frac{i, raw % sum}
		used += out[i]
	}
	rem := total - used
	sort.SliceStable(left, func(a, b int) bool {
		if left[a].rem != left[b].rem {
			return left[a].rem > left[b].rem
		}
		return left[a].i < left[b].i
	})
	for i := 0; i < rem && i < n; i++ {
		out[left[i].i]++
	}
	for i := range out {
		if out[i] < 1 && total >= n {
			out[i] = 1
		}
	}
	return out
}
