package main

import (
	"fmt"
	"math/rand"
	"testing"
)

func generateNumbers(n int) []int {
	numbers := make([]int, n)
	for i := 0; i < n; i++ {
		numbers[i] = rand.Intn(1000)
	}
	return numbers
}

func BenchmarkCalculateSmall(b *testing.B) {
	numbers := generateNumbers(10)
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		calculate(numbers)
	}
}

func BenchmarkCalculateMedium(b *testing.B) {
	numbers := generateNumbers(100)
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		calculate(numbers)
	}
}

func BenchmarkCalculateLarge(b *testing.B) {
	numbers := generateNumbers(1000)
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		calculate(numbers)
	}
}

func BenchmarkParseNumbers(b *testing.B) {
	input := ""
	for i := 0; i < 100; i++ {
		if i > 0 {
			input += ","
		}
		input += fmt.Sprintf("%d", rand.Intn(1000))
	}

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		parseNumbers(input)
	}
}
