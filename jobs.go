package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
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

type JobListItem struct {
	ID        int64           `json:"id"`
	Status    string          `json:"status"`
	CreatedAt time.Time       `json:"createdAt"`
	Document  json.RawMessage `json:"document"`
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

func ackJobHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		jobID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil {
			http.Error(w, "invalid job id", http.StatusBadRequest)
			return
		}

		now := time.Now().UTC()

		result, err := db.Exec(`
			UPDATE jobs
			SET status = ?, acked_at = ?, updated_at = ?
			WHERE id = ? AND status = ?
		`, "acked", now, now, jobID, "queued")

		if err != nil {
			http.Error(w, "failed to acknowledge job", http.StatusInternalServerError)
			return
		}

		rows, err := result.RowsAffected()
		if err != nil {
			http.Error(w, "failed to check update", http.StatusInternalServerError)
			return
		}

		if rows == 0 {
			http.Error(w, "job not found or already acknowledged", http.StatusNotFound)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"id":     jobID,
			"status": "acked",
		})
	}
}

func listJobsHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rows, err := db.Query(`
		SELECT id, status, created_at, document_json
		FROM jobs
		ORDER BY id DESC
	`)

		if err != nil {
			http.Error(w, "server error", http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		// slice
		jobs := make([]JobListItem, 0)

		for rows.Next() {
			var (
				job          JobListItem
				documentJSON string
			)

			err := rows.Scan(
				&job.ID,
				&job.Status,
				&job.CreatedAt,
				&documentJSON,
			)
			if err != nil {
				http.Error(w, "server error", http.StatusInternalServerError)
				return
			}

			job.Document = json.RawMessage(documentJSON)
			jobs = append(jobs, job)
		}

		if err := rows.Err(); err != nil {
			http.Error(w, "server error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "private, no-store")
		json.NewEncoder(w).Encode(jobs)
	}
}

func jobHandler(db *sql.DB) http.HandlerFunc {
	createHandler := createJobHandler(db)
	listHandler := listJobsHandler(db)

	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			listHandler(w, r)
		case http.MethodPost:
			createHandler(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	}
}
