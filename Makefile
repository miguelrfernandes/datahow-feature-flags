.PHONY: run test fmt

run:
	go run .

test:
	go test ./... -v -count=1

fmt:
	gofmt -w .
