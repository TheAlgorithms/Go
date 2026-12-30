package dynamic_test

import (
	"fmt"
	"testing"

	"github.com/TheAlgorithms/Go/dynamic"
)

func TestLongestBitonicSubsequence(t *testing.T) {
	td := []struct {
		elements    []int
		expectedLen int
	}{
		{[]int{}, 0},
		{[]int{1}, 1},
		{[]int{5}, 1},
		{[]int{1, 2, 3, 4, 5}, 5},            // purely increasing
		{[]int{5, 4, 3, 2, 1}, 5},            // purely decreasing
		{[]int{7, 7, 7, 7}, 1},               // all equal
		{[]int{2, 2, 1}, 2},                  // 2, 1
		{[]int{1, 11, 2, 10, 4, 5, 2, 1}, 6}, // 1, 2, 10, 4, 2, 1
		{[]int{12, 11, 40, 5, 3, 1}, 5},      // 11, 40, 5, 3, 1
		{[]int{0, 8, 4, 12, 2, 10, 6, 14, 1, 9, 5, 13, 3, 11, 7, 15}, 7},
		{[]int{1, 2, 5, 3, 2}, 5}, // 1, 2, 5, 3, 2
		{[]int{10, 20, 30}, 3},
		{[]int{30, 20, 10}, 3},
		{[]int{1, 3, 5, 3, 1}, 5},
		{[]int{80, 60, 30, 40, 20, 10}, 5}, // 80, 60, 30, 20, 10
		{[]int{10, 10, 10}, 1},
		{[]int{1, 2, 2, 1}, 3}, // 1, 2, 1
		{[]int{5, 6, 7, 8, 9, 1}, 6},
		{[]int{1, 5, 2, 4, 3}, 4}, // 1, 5, 4, 3
		{[]int{9, 8, 1, 2, 3}, 3}, // 1, 2, 3
		{[]int{3, 3, 3, 4}, 2},    // 3, 4
	}
	for _, tc := range td {
		t.Run(fmt.Sprint("test with", tc.elements), func(t *testing.T) {
			actualLen := dynamic.LongestBitonicSubsequence(tc.elements)
			if tc.expectedLen != actualLen {
				t.Fatalf("expecting a sequence of len %d to be found but the actual len was %d; input: %v", tc.expectedLen, actualLen, tc.elements)
			}
		})
	}
}

// TestLongestBitonicSubsequenceLarge guards against any fixed-size internal
// buffer and verifies behaviour on a large bitonic mountain with a duplicated
// peak (only one copy of the peak can be taken under strict monotonicity).
func TestLongestBitonicSubsequenceLarge(t *testing.T) {
	const size = 250
	elements := make([]int, 0, 2*size)
	for i := 1; i <= size; i++ {
		elements = append(elements, i)
	}
	for i := size; i >= 1; i-- {
		elements = append(elements, i)
	}
	if actualLen := dynamic.LongestBitonicSubsequence(elements); actualLen != 2*size-1 {
		t.Fatalf("expecting a sequence of len %d to be found but the actual len was %d", 2*size-1, actualLen)
	}

	inc := make([]int, 100)
	dec := make([]int, 100)
	for i := range inc {
		inc[i] = i + 1
		dec[i] = 100 - i
	}
	if actualLen := dynamic.LongestBitonicSubsequence(inc); actualLen != 100 {
		t.Fatalf("expecting a sequence of len 100 to be found but the actual len was %d", actualLen)
	}
	if actualLen := dynamic.LongestBitonicSubsequence(dec); actualLen != 100 {
		t.Fatalf("expecting a sequence of len 100 to be found but the actual len was %d", actualLen)
	}
}
