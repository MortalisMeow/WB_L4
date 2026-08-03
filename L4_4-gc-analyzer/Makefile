.PHONY: build test run demo clean

build:
	go build -o gc-analyzer

test:
	go test ./... -v

run: build
	./gc-analyzer -port 8080

demo:
	go run demo/main.go

clean:
	rm -f gc-analyzer