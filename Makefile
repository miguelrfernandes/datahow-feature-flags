.PHONY: run test lint fmt docker-build docker-run

run:
	go run .

test:
	go test ./... -v -count=1

lint:
	golangci-lint run

fmt:
	gofmt -w .

docker-build:
	docker build -t datahow-feature-flags:latest .

docker-run:
	docker run -p 8080:8080 -e PORT=8080 datahow-feature-flags:latest
