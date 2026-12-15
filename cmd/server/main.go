package main

import (
	"ai-knowledge-hub/internal/document"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		j, err := json.Marshal(map[string]string{"status": "OK", "service": "ai-knowledge-hub"})
		if err != nil {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write(j)
	})

	pool, err := ConnectionCheck()
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	repo := document.NewPostgresRepository(pool)
	service := document.NewService(repo)
	handler := document.NewHandler(service)

	http.HandleFunc("/documents", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			handler.HandlerDocument(w, r)
		case http.MethodGet:
			handler.HandlerGetAllDocuments(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	http.HandleFunc("/documents/{id}", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			handler.HandlerGetDocumentByID(w, r)
		case http.MethodDelete:
			handler.HandlerDeleteDocumentByID(w, r)
		case http.MethodPut:
			handler.HandlerUpdateDocumentByID(w, r)
		case http.MethodPatch:
			handler.HandlerPatchDocumentByID(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	fmt.Println("Starting server on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}

func ConnectionCheck() (*pgxpool.Pool, error) {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, "postgres://postgres:postgres@localhost:5432/ai_knowledge_hub")

	if err != nil {
		return nil, err
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}

	return pool, nil
}
