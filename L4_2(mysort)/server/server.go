package server

import (
	"encoding/json"
	"fmt"
	"mysort/sort"
	"net"
	"sync"
)

type Task struct {
	ID    string   `json:"id"`
	Lines []string `json:"lines"`
}

type Result struct {
	TaskID string   `json:"task_id"`
	Lines  []string `json:"lines"`
}

type Server struct {
	addr    string
	peers   []string
	ln      net.Listener
	mu      sync.Mutex
	results map[string][][]string
	done    map[string]chan []string
	quorum  int
}

func New(addr string, peers []string) *Server {
	return &Server{
		addr:    addr,
		peers:   peers,
		results: make(map[string][][]string),
		done:    make(map[string]chan []string),
	}
}

func (s *Server) Start() error {
	ln, err := net.Listen("tcp", s.addr)
	if err != nil {
		return err
	}
	s.ln = ln

	go s.accept()

	return nil
}

func (s *Server) accept() {
	for {
		conn, err := s.ln.Accept()
		if err != nil {
			return
		}
		go s.handle(conn)
	}
}

func (s *Server) handle(conn net.Conn) {
	defer conn.Close()

	var task Task
	if err := json.NewDecoder(conn).Decode(&task); err != nil {
		return
	}

	result := Result{
		TaskID: task.ID,
		Lines:  sort.SortSlice(task.Lines),
	}

	json.NewEncoder(conn).Encode(result)
}

func (s *Server) Distribute(taskID string, allLines []string) []string {
	total := 1 + len(s.peers)
	s.quorum = total/2 + 1

	chunks := chunkSlice(allLines, total)

	s.mu.Lock()
	s.results[taskID] = make([][]string, 0)
	s.done[taskID] = make(chan []string, 1)
	s.mu.Unlock()

	var wg sync.WaitGroup

	for i, chunk := range chunks {
		wg.Add(1)

		if i == 0 {
			go func() {
				defer wg.Done()
				res := sort.SortSlice(chunk)
				s.collect(taskID, res)
			}()
		} else {
			peerIdx := i - 1
			go func(idx int, lines []string) {
				defer wg.Done()
				res := s.sendToPeer(s.peers[idx], taskID, lines)
				if res != nil {
					s.collect(taskID, res)
				}
			}(peerIdx, chunk)
		}
	}

	go func() {
		wg.Wait()
		s.mu.Lock()
		results := s.results[taskID]
		s.mu.Unlock()

		merged := results[0]
		for i := 1; i < len(results); i++ {
			merged = sort.Merge(merged, results[i])
		}

		s.mu.Lock()
		ch := s.done[taskID]
		s.mu.Unlock()

		select {
		case ch <- merged:
		default:
		}
	}()

	select {
	case result := <-s.done[taskID]:
		return result
	}
}

func (s *Server) sendToPeer(addr, taskID string, lines []string) []string {
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		return nil
	}
	defer conn.Close()

	task := Task{
		ID:    taskID,
		Lines: lines,
	}

	if err := json.NewEncoder(conn).Encode(task); err != nil {
		return nil
	}

	var result Result
	if err := json.NewDecoder(conn).Decode(&result); err != nil {
		return nil
	}

	return result.Lines
}

func (s *Server) collect(taskID string, res []string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.results[taskID] = append(s.results[taskID], res)
}

func (s *Server) Stop() {
	if s.ln != nil {
		s.ln.Close()
	}
}

func chunkSlice(slice []string, n int) [][]string {
	if n <= 0 {
		n = 1
	}

	chunks := make([][]string, n)
	chunkSize := len(slice) / n
	remainder := len(slice) % n

	start := 0
	for i := 0; i < n; i++ {
		size := chunkSize
		if i < remainder {
			size++
		}

		end := start + size
		if end > len(slice) {
			end = len(slice)
		}

		chunks[i] = slice[start:end]
		start = end
	}

	return chunks
}

func ParsePeers(peersStr string) []string {
	if peersStr == "" {
		return nil
	}

	var result []string
	current := ""
	for _, c := range peersStr {
		if c == ',' {
			if current != "" {
				result = append(result, current)
				current = ""
			}
		} else {
			current += string(c)
		}
	}
	if current != "" {
		result = append(result, current)
	}

	return result
}

func ParseAddr(port int) string {
	return fmt.Sprintf(":%d", port)
}
