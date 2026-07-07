.PHONY: run test lint fmt

run:
	go run .

test:
	go test ./... -v -count=1

lint:
	golangci-lint run

fmt:
	gofmt -w .
