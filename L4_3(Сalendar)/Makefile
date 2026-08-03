.PHONY: build test run clean

build:
	go build -o calendar-server

test:
	go test ./... -v

run: build
	./calendar-server -port 8080

clean:
	rm -f calendar-server