package server

import (
	"fmt"
	"testing"
	"time"
)

func TestChunkSlice(t *testing.T) {
	lines := []string{"a", "b", "c", "d", "e"}
	chunks := chunkSlice(lines, 2)

	if len(chunks) != 2 {
		t.Fatalf("expected 2 chunks, got %d", len(chunks))
	}

	total := 0
	for _, c := range chunks {
		total += len(c)
	}
	if total != len(lines) {
		t.Errorf("lost lines: %d vs %d", total, len(lines))
	}
}

func TestServerDistributeLocal(t *testing.T) {
	peers := []string{":29001", ":29002"}

	s0 := New(":29000", peers[1:])
	s1 := New(":29001", nil)
	s2 := New(":29002", nil)

	s0.Start()
	s1.Start()
	s2.Start()

	time.Sleep(100 * time.Millisecond)

	lines := make([]string, 50)
	for i := 0; i < 50; i++ {
		lines[i] = fmt.Sprintf("line-%03d", 50-i)
	}

	result := s0.Distribute("test1", lines)

	if len(result) != 50 {
		t.Fatalf("expected 50 lines, got %d", len(result))
	}

	for i := 1; i < len(result); i++ {
		if result[i-1] > result[i] {
			t.Errorf("not sorted at position %d: '%s' > '%s'", i, result[i-1], result[i])
		}
	}

	s0.Stop()
	s1.Stop()
	s2.Stop()
}

func TestParsePeers(t *testing.T) {
	peers := ParsePeers(":1,:2,:3")
	if len(peers) != 3 {
		t.Fatalf("expected 3 peers, got %d", len(peers))
	}
}
