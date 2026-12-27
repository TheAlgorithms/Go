package math

import (
	"math"
)

// IsPowOfTwoUseLog This function checks if a number is a power of two using the logarithm.
// The limiting degree can be from 0 to 63.
// See alternatives in the binary package.
func IsPowOfTwoUseLog(number float64) bool {
	if number == 0 || math.Round(number) == math.MaxInt64 {
		return false
	}
	log := math.Log2(number)
	// the logarithm is rounded: near 2^50 it is whole for other numbers too
	return log == math.Round(log) && math.Ldexp(1, int(log)) == number
}
