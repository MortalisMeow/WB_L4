run:
	go run .

bench:
	go test -bench=. -benchmem

test:
	go test

cpu:
	go tool pprof http://localhost:8080/debug/pprof/profile?seconds=30

heap:
	go tool pprof http://localhost:8080/debug/pprof/heap

trace:
	curl http://localhost:8080/debug/pprof/trace?seconds=5 > trace.out
	go tool trace trace.out