package main

import (
	"fmt"
	"net/http"
	"runtime"
	"time"
)

func allocate() {
	var data [][]byte
	for i := 0; i < 10; i++ {
		chunk := make([]byte, 1024*1024)
		for j := range chunk {
			chunk[j] = byte(j % 256)
		}
		data = append(data, chunk)
		time.Sleep(100 * time.Millisecond)
	}
	runtime.GC()
	data = nil
	runtime.GC()
}

func main() {
	fmt.Println("Demo: generating GC load...")

	http.HandleFunc("/load", func(w http.ResponseWriter, r *http.Request) {
		go allocate()
		fmt.Fprintf(w, "allocation started\n")
	})

	http.HandleFunc("/load-heavy", func(w http.ResponseWriter, r *http.Request) {
		for i := 0; i < 3; i++ {
			go allocate()
		}
		fmt.Fprintf(w, "heavy allocation started\n")
	})

	fmt.Println("Demo server on :8081")
	http.ListenAndServe(":8081", nil)
}
