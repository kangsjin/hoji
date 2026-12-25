# Hoji

Hoji is a Go backend server for a personal smart printer project.

## Why Do I Need It?

Hoji stores print documents in a database and provides queued jobs when the printer requests them.

The goal is to send documents to the server and print them using an ESP32 and a thermal printer. The ESP32 will contact the server over HTTPS every 30 seconds, check the print queue, retrieve a job, and send it to the printer.

## Current Features

- `GET /health`: Check the server status
- `POST /jobs`: Create a print job
- Store jobs in the SQLite `jobs` table
- Manage newly created jobs with the `queued` status
- Deploy the Go server to an Ubuntu VPS with `systemd`
- Expose the API through `api.nijoos.com` using Caddy and HTTPS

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
go mod tidy
go run .
```

The server runs at `http://localhost:8080`. A local SQLite database file named `printer.db` is created when the server starts.

## API Examples

Check the server status:

```bash
curl http://localhost:8080/health
```

Create a print job:

```bash
curl -i -X POST http://localhost:8080/jobs \
  -H "Content-Type: application/json" \
  -d '{"text":"오늘 할 일"}'
```

The same health check can be sent to the production API:

```bash
curl -i https://api.nijoos.com/health
```

Example response:

```json
{
  "id": 1,
  "status": "queued",
  "text": "오늘 할 일"
}
```
