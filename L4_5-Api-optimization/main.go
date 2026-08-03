package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	_ "net/http/pprof"
)

type Response struct {
	Result int64 `json:"result"`
}

func sumHandler(w http.ResponseWriter, r *http.Request) {
	nStr := r.URL.Query().Get("n")
	n, err := strconv.Atoi(nStr)
	if err != nil || n < 0 {
		http.Error(w, "invalid n", http.StatusBadRequest)
		return
	}

	var sum int64

	for i := 0; i <= n; i++ {
		sum += int64(i * i)
	}

	resp := Response{
		Result: sum,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func main() {
	http.HandleFunc("/sum", sumHandler)

	log.Println("Server started on :8080")
	log.Println("API: http://localhost:8080/sum?n=100000")
	log.Println("pprof: http://localhost:8080/debug/pprof/")

	log.Fatal(http.ListenAndServe(":8080", nil))
}
