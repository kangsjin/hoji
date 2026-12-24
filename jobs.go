package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

type JobRequest struct {
	Text string `json:"text"`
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