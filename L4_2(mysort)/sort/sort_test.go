package sort

import (
	"strings"
	"testing"
)

func TestSortLines(t *testing.T) {
	input := "banana\napple\ncherry\n"
	r := strings.NewReader(input)

	result := SortLines(r)

	if len(result) != 3 {
		t.Fatalf("expected 3 lines, got %d", len(result))
	}

	expected := []string{"apple", "banana", "cherry"}
	for i, line := range result {
		if line != expected[i] {
			t.Errorf("line %d: expected '%s', got '%s'", i, expected[i], line)
		}
	}
}

func TestSortSlice(t *testing.T) {
	lines := []string{"zebra", "apple", "mango"}

	result := SortSlice(lines)

	if result[0] != "apple" {
		t.Errorf("expected 'apple', got '%s'", result[0])
	}
	if result[2] != "zebra" {
		t.Errorf("expected 'zebra', got '%s'", result[2])
	}
}

func TestMerge(t *testing.T) {
	a := []string{"apple", "cherry", "mango"}
	b := []string{"banana", "grape", "zebra"}

	result := Merge(a, b)

	expected := []string{"apple", "banana", "cherry", "grape", "mango", "zebra"}
	if len(result) != len(expected) {
		t.Fatalf("expected %d lines, got %d", len(expected), len(result))
	}

	for i := range expected {
		if result[i] != expected[i] {
			t.Errorf("pos %d: expected '%s', got '%s'", i, expected[i], result[i])
		}
	}
}

func TestMergeEmpty(t *testing.T) {
	a := []string{"apple", "banana"}
	b := []string{}

	result := Merge(a, b)
	if len(result) != 2 {
		t.Fatalf("expected 2 lines, got %d", len(result))
	}
}
