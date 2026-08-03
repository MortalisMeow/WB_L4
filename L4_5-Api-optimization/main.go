package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

type Response struct {
	Sum    int     `json:"sum"`
	Count  int     `json:"count"`
	Avg    float64 `json:"avg"`
	Max    int     `json:"max"`
	Min    int     `json:"min"`
	Values []int   `json:"values"`
}

func calculate(numbers []int) Response {
	sum := 0
	max := numbers[0]
	min := numbers[0]

	for _, n := range numbers {
		sum += n
		if n > max {
			max = n
		}
		if n < min {
			min = n
		}
	}

	avg := float64(sum) / float64(len(numbers))

	sorted := make([]int, len(numbers))
	copy(sorted, numbers)

	for i := 0; i < len(sorted); i++ {
		for j := i + 1; j < len(sorted); j++ {
			if sorted[i] > sorted[j] {
				sorted[i], sorted[j] = sorted[j], sorted[i]
			}
		}
	}

	return Response{
		Sum:    sum,
		Count:  len(numbers),
		Avg:    avg,
		Max:    max,
		Min:    min,
		Values: sorted,
	}
}

func parseNumbers(input string) []int {
	parts := strings.Split(input, ",")
	numbers := make([]int, 0, len(parts))

	for _, p := range parts {
		p = strings.TrimSpace(p)
		n, err := strconv.Atoi(p)
		if err != nil {
			continue
		}
		numbers = append(numbers, n)
	}

	return numbers
}

func handler(w http.ResponseWriter, r *http.Request) {
	numbersStr := r.URL.Query().Get("numbers")
	if numbersStr == "" {
		http.Error(w, "numbers required", http.StatusBadRequest)
		return
	}

	numbers := parseNumbers(numbersStr)

	if len(numbers) == 0 {
		http.Error(w, "no valid numbers", http.StatusBadRequest)
		return
	}

	result := calculate(numbers)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func main() {
	http.HandleFunc("/api/calculate", handler)

	port := ":8080"
	fmt.Printf("Server starting on %s\n", port)
	http.ListenAndServe(port, nil)
}
