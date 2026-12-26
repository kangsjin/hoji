.PHONY: run test fmt tidy build

run:
	@test -f .env || (echo "Missing .env. Copy .env.example to .env first."; exit 1)
	@set -a; . ./.env; set +a; go run .

test:
	go test ./...

fmt:
	gofmt -w *.go

tidy:
	go mod tidy

build:
	go build -o hoji-server .
