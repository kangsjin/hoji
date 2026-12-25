package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"time"
)

type PrintDocument struct {
	Version int         `json:"version"`
	Lines   []PrintLine `json:"lines"`
}

type PrintLine struct {
	Text     string `json:"text"`
	FontSize string `json:"fontSize"`
	Bold     bool   `json:"bold"`
	Align    string `json:"align"`
}

func createJobHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var document PrintDocument
		if err := json.NewDecoder(r.Body).Decode(&document); err != nil {
			http.Error(w, "invalid JSON", http.StatusBadRequest)
			return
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
			"id":       jobID,
			"status":   "queued",
			"document": document,
		}

		json.NewEncoder(w).Encode(response)
	}
}

func getNextJobHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var (
			jobID        int64
			documentJSON string
		)

		err := db.QueryRow(`
			SELECT id, document_json
			FROM jobs
			WHERE status = ?
			ORDER BY id ASC
			LIMIT 1
		`, "queued").Scan(&jobID, &documentJSON)

		if errors.Is(err, sql.ErrNoRows) {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		if err != nil {
			http.Error(w, "fail to get next job", http.StatusInternalServerError)
			return
		}

		response := struct {
			ID       int64           `json:"id"`
			Document json.RawMessage `json:"document"`
		}{
			ID:       jobID,
			Document: json.RawMessage(documentJSON),
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)

	}
}
