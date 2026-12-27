.PHONY: run test fmt tidy build deploy-prod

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

deploy-prod:
	git pull --ff-only
	go test ./...
	go build -o hoji-server .
	sudo systemctl restart hoji
	sudo env TERM=xterm-256color SYSTEMD_PAGER=cat systemctl status hoji --no-pager
