package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"
)

type JobRequest struct {
	Text string `json:"text"`
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	res := map[string]string{
		"status": "ok",
	}

	json.NewEncoder(w).Encode(res)
}

func createJobHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var job JobRequest
		err := json.NewDecoder(r.Body).Decode(&job)

		if err != nil {
			http.Error(w, "invalid JSON", http.StatusBadRequest)
			return
		}

		if strings.TrimSpace(job.Text) == "" {
			http.Error(w, "text is required", http.StatusBadRequest)
			return
		}

		text := job.Text

		document := map[string]string{
			"type": "text",
			"text": text,
		}

		documentJSON, err := json.Marshal(document)
		if err != nil {
			http.Error(w, "failed to create document", http.StatusInternalServerError)
			return
		}

		now := time.Now().UTC()

		result, err := db.Exec(`
			INSERT INTO jobs (
				document_json,
				status,
				created_at,
				updated_at
			) VALUES (?, ?, ?, ?)
		`,
			string(documentJSON),
			"queued",
			now,
			now,
		)

		if err != nil {
			http.Error(w, "failed to save job", http.StatusInternalServerError)
			return
		}

		jobID, err := result.LastInsertId()
		if err != nil {
			http.Error(w, "failed to get job id", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		response := map[string]any{
			"id":     jobID,
			"status": "queued",
			"text":   text,
		}

		json.NewEncoder(w).Encode(response)
	}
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

	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/jobs", createJobHandler(db))

	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}
