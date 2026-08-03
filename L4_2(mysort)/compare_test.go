package main

import (
	"fmt"
	"mysort/server"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestCompareWithOriginalSort(t *testing.T) {
	input := "banana\napple\ncherry\ndate\nelderberry\nfig\ngrape\n"
	tmpFile := "/tmp/mysort_compare_test.txt"
	os.WriteFile(tmpFile, []byte(input), 0644)
	defer os.Remove(tmpFile)

	goCmd := exec.Command("./mysort", "-file", tmpFile)
	goOutput, err := goCmd.Output()
	if err != nil {
		t.Skip("mysort binary not found, build it first")
	}

	sortCmd := exec.Command("sort", tmpFile)
	sortOutput, err := sortCmd.Output()
	if err != nil {
		t.Skip("original sort not available")
	}

	goResult := strings.TrimSpace(string(goOutput))
	sortResult := strings.TrimSpace(string(sortOutput))

	if goResult != sortResult {
		t.Errorf("outputs differ\nmysort:\n%s\n\nsort:\n%s", goResult, sortResult)
	}
}

func TestDistributedVsOriginal(t *testing.T) {
	lines := make([]string, 1000)
	for i := 0; i < 1000; i++ {
		lines[i] = fmt.Sprintf("line-%04d", 1000-i)
	}
	input := strings.Join(lines, "\n")

	tmpFile := "/tmp/mysort_compare_large.txt"
	os.WriteFile(tmpFile, []byte(input), 0644)
	defer os.Remove(tmpFile)

	sortCmd := exec.Command("sort", tmpFile)
	sortOutput, _ := sortCmd.Output()
	sortResult := strings.TrimSpace(string(sortOutput))

	s0 := server.New(":59000", []string{":59001", ":59002"})
	s1 := server.New(":59001", nil)
	s2 := server.New(":59002", nil)

	s0.Start()
	s1.Start()
	s2.Start()

	time.Sleep(100 * time.Millisecond)

	scanner := strings.NewReader(input)
	var allLines []string
	for {
		var line string
		_, err := fmt.Fscanln(scanner, &line)
		if err != nil {
			break
		}
		allLines = append(allLines, line)
	}
	if len(allLines) == 0 {
		allLines = strings.Split(input, "\n")
	}

	result := s0.Distribute("bench", allLines)
	distResult := strings.Join(result, "\n")

	if distResult != sortResult {
		diffCount := 0
		r1 := strings.Split(sortResult, "\n")
		r2 := strings.Split(distResult, "\n")
		for i := 0; i < len(r1) && i < len(r2); i++ {
			if r1[i] != r2[i] {
				diffCount++
				if diffCount <= 5 {
					t.Errorf("diff at %d: sort='%s' mysort='%s'", i, r1[i], r2[i])
				}
			}
		}
		t.Fatalf("total diffs: %d", diffCount)
	}

	s0.Stop()
	s1.Stop()
	s2.Stop()
}
