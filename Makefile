BINARY_NAME=logsherlock

.PHONY: all build test clean install

all: build

build:
	go build -o bin/$(BINARY_NAME) main.go

test:
	go test ./...

clean:
	go clean
	rm -f bin/$(BINARY_NAME)

install:
	go install
