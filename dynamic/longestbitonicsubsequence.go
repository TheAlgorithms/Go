// longestbitonicsubsequence.go
// description: Implementation of the Longest Bitonic Subsequence using dynamic programming
// reference: https://en.wikipedia.org/wiki/Longest_bitonic_subsequence
// time complexity: O(n^2)
// space complexity: O(n)

package dynamic

import (
	"github.com/TheAlgorithms/Go/math/max"
)

// LongestBitonicSubsequence returns the length of the longest bitonic subsequence,
// i.e. a subsequence that first strictly increases and then strictly decreases.
// Either part may be empty, so a purely increasing or purely decreasing
// subsequence is also considered bitonic.
func LongestBitonicSubsequence(elements []int) int {
	n := len(elements)
	if n == 0 {
		return 0
	}

	// increasing[i] is the length of the longest strictly increasing
	// subsequence ending at index i.
	increasing := make([]int, n)
	for i := range increasing {
		increasing[i] = 1
		for j := 0; j < i; j++ {
			if elements[i] > elements[j] && increasing[i] < increasing[j]+1 {
				increasing[i] = increasing[j] + 1
			}
		}
	}

	// decreasing[i] is the length of the longest strictly decreasing
	// subsequence starting at index i.
	decreasing := make([]int, n)
	for i := n - 1; i >= 0; i-- {
		decreasing[i] = 1
		for j := i + 1; j < n; j++ {
			if elements[i] > elements[j] && decreasing[i] < decreasing[j]+1 {
				decreasing[i] = decreasing[j] + 1
			}
		}
	}

	// Index i is treated as the peak; it is counted in both tables.
	res := 0
	for i := range elements {
		res = max.Int(res, increasing[i]+decreasing[i]-1)
	}
	return res
}
