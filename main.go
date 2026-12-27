package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"os"
)

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	res := map[string]string{
		"status": "ok",
	}

	json.NewEncoder(w).Encode(res)
}

func rootHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"service": "hoji-api",
		"status":  "ok",
		"message": "Guten Tag",
	})
}

func createJobsTable(db *sql.DB) error {
	_, err := db.Exec(`
        CREATE TABLE IF NOT EXISTS jobs (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            document_json TEXT NOT NULL,
            status TEXT NOT NULL,
            created_at DATETIME NOT NULL,
            updated_at DATETIME NOT NULL,
            leased_at DATETIME,
            lease_expires_at DATETIME,
            lease_token_hash TEXT,
            attempt_count INTEGER NOT NULL DEFAULT 0,
            acked_at DATETIME,
            error_message TEXT
        );
    `)

	if err != nil {
		return err
	}

	return nil
}

func main() {
	db, err := openDatabase()

	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	if err := createJobsTable(db); err != nil {
		log.Fatal(err)
	}

	jwtSecret := os.Getenv("HOJI_API_JWT_SECRET")
	if jwtSecret == "" {
		log.Fatal("HOJI_API_JWT_SECRET is not set")
	}

	deviceToken := os.Getenv("HOJI_ESP32_DEVICE_TOKEN")
	if deviceToken == "" {
		log.Fatal("HOJI_ESP32_DEVICE_TOKEN is not set")
	}

	http.HandleFunc("/", rootHandler)
	http.HandleFunc("/health", healthHandler)
	http.Handle("/jobs", jwtAuthMiddleware(jwtSecret, jobHandler(db)))
	http.Handle(
		"/jobs/next",
		deviceTokenMiddleware(
			deviceToken,
			getNextJobHandler(db),
		),
	)
	http.Handle(
		"/jobs/{id}/ack",
		deviceTokenMiddleware(
			deviceToken,
			ackJobHandler(db),
		),
	)

	if err := http.ListenAndServe("127.0.0.1:8080", nil); err != nil {
		log.Fatal(err)
	}
}
