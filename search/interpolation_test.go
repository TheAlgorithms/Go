package search

import (
	"fmt"
	"testing"
)

func ExampleInterpolation() {
	data := []int{1, 2, 9, 20, 31, 45, 63, 70, 100}
	fmt.Println(Interpolation(data, 100))
	// Output: 8 <nil>
}

func TestInterpolation(t *testing.T) {
	for _, test := range searchTests {
		actualValue, actualError := Interpolation(test.data, test.key)
		if actualValue != test.expected {
			t.Errorf("test '%s' failed: input array '%v' with key '%d', expected '%d', get '%d'", test.name, test.data, test.key, test.expected, actualValue)
		}
		if actualError != test.expectedError {
			t.Errorf("test '%s' failed: input array '%v' with key '%d', expected error '%s', get error '%s'", test.name, test.data, test.key, test.expectedError, actualError)
		}
	}
}

func BenchmarkInterpolation(b *testing.B) {
	testCase := generateBenchmarkTestCase()
	b.ResetTimer() // exclude time taken to generate test case
	for i := 0; i < b.N; i++ {
		_, _ = Interpolation(testCase, i)
	}
}
