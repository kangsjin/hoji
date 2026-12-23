# Hoji

Hoji is a Go backend server for a personal smart printer project.

## Why Do I Need It?

Hoji stores print documents in a database and provides queued jobs when the printer requests them.

The goal is to send documents to the server and print them using an ESP32 and a thermal printer. The ESP32 will contact the server every 30 seconds, check the print queue, retrieve a job, and send it to the printer.

## Current Features

- `GET /health`: Check the server status
- `POST /jobs`: Create a print job
- Store jobs in the SQLite `jobs` table
- Manage newly created jobs with the `queued` status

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

Example response:

```json
{
  "id": 1,
  "status": "queued",
  "text": "오늘 할 일"
}
```
