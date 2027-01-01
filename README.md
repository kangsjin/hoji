# Hoji

Hoji is a personal smart-printer system. A web UI creates structured print documents, a Go server stores them in a SQLite queue, and an ESP32 retrieves and prints them on an EM5820 thermal printer.

![Hoji architecture showing the web app, Go and SQLite server, ESP32, and thermal printer](docs/hoji-architecture.png)

### Related Repositories

- [hoji-ui](https://github.com/kangsjin/hoji-ui) - Web app for composing and submitting print jobs.
- [hoji-firmware](https://github.com/kangsjin/hoji-firmware) - ESP32 firmware that polls the server and drives the thermal printer.

## Why Do I Need It?

Hoji stores structured print documents and provides queued jobs when the printer requests them. The ESP32 contacts the server over HTTPS every 30 seconds, parses the document, sends ESC/POS data to the printer, and acknowledges the job.

## Current Features

- `GET /health`: Check the server status
- `POST /jobs`: Create a structured print job
- `GET /jobs`: List all jobs in newest-first order
- `GET /jobs/next`: Return the next queued job to the printer
- `POST /jobs/{id}/ack`: Mark a printed job as acknowledged
- Store jobs in the SQLite `jobs` table
- Authenticate API requests with UI-issued HS256 JWTs
- Poll the API from ESP32 every 30 seconds and print through ESC/POS
- Deploy the Go server to an Ubuntu VPS with `systemd`
- Expose the API through Cloudflare, Caddy, and HTTPS

## Production Environment

The production API is served through:

```text
https://api.nijoos.com
```

The request flow is:

```text
Client or ESP32
        ↓ HTTPS
Cloudflare
        ↓ HTTPS (Full strict)
Caddy on the VPS
        ↓ HTTP 127.0.0.1:8080
Hoji Go server
        ↓
SQLite jobs table
```

The Go server listens on `127.0.0.1:8080`, so it is not directly exposed to the Internet. Caddy handles the public HTTPS connection and reverse proxies requests to Hoji.

## Run Locally

```bash
cp .env.example .env
make run
```

Set `HOJI_API_JWT_SECRET` in `.env` before running the server. The server runs at
`http://localhost:8080`, and a local SQLite database file named `printer.db` is created
when the server starts.

Useful commands:

```bash
make test
make fmt
make tidy
make build
```
