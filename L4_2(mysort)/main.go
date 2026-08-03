package main

import (
	"bufio"
	"flag"
	"fmt"
	"mysort/server"
	"os"
)

func main() {
	port := flag.Int("port", 0, "server port (0 = local mode)")
	peersStr := flag.String("peers", "", "comma-separated peer addresses")
	file := flag.String("file", "", "input file (stdin if empty)")

	flag.Parse()

	var lines []string

	if *file != "" {
		f, err := os.Open(*file)
		if err != nil {
			fmt.Fprintf(os.Stderr, "cannot open file: %v\n", err)
			os.Exit(1)
		}
		defer f.Close()

		scanner := bufio.NewScanner(f)
		for scanner.Scan() {
			lines = append(lines, scanner.Text())
		}
	} else {
		scanner := bufio.NewScanner(os.Stdin)
		for scanner.Scan() {
			lines = append(lines, scanner.Text())
		}
	}

	if len(lines) == 0 {
		return
	}

	peers := server.ParsePeers(*peersStr)

	if *port == 0 && len(peers) == 0 {
		s := server.New(":0", nil)
		result := s.Distribute("local", lines)
		for _, line := range result {
			fmt.Println(line)
		}
		return
	}

	addr := server.ParseAddr(*port)
	s := server.New(addr, peers)
	s.Start()

	result := s.Distribute("distributed", lines)

	for _, line := range result {
		fmt.Println(line)
	}

	s.Stop()
}
