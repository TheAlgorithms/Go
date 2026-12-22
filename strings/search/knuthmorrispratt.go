package search

// KnuthMorrisPratt returns the starting indices of all occurrences of
// pattern in text using the Knuth-Morris-Pratt algorithm.
//
// Time complexity: O(len(text) + len(pattern)).
// Space complexity: O(len(pattern)).
func KnuthMorrisPratt(text, pattern string) []int {
	if len(pattern) == 0 || len(pattern) > len(text) {
		return nil
	}

	// Build the longest proper prefix which is also a suffix table.
	lps := make([]int, len(pattern))
	for i, length := 1, 0; i < len(pattern); {
		if pattern[i] == pattern[length] {
			length++
			lps[i] = length
			i++
		} else if length > 0 {
			length = lps[length-1]
		} else {
			i++
		}
	}

	var matches []int
	for i, j := 0, 0; i < len(text); {
		if text[i] == pattern[j] {
			i++
			j++
			if j == len(pattern) {
				matches = append(matches, i-j)
				j = lps[j-1]
			}
		} else if j > 0 {
			j = lps[j-1]
		} else {
			i++
		}
	}
	return matches
}
