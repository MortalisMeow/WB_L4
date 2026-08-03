.PHONY: build test compare clean

build:
	go build -o mysort

test:
	go test ./...

compare: build
	./compare_test.sh
	go test -run TestCompareWithOriginalSort -v
	go test -run TestDistributedVsOriginal -v

clean:
	rm -f mysort