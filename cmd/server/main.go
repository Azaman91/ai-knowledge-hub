package main

import (
	"ai-knowledge-hub/internal/document"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}))

	slog.SetDefault(logger)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		j, err := json.Marshal(map[string]string{"status": "OK", "service": "ai-knowledge-hub"})
		if err != nil {
			logger.Error("Internal server error", "error", err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write(j)
	})

	pool, err := ConnectionCheck()
	if err != nil {
		logger.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer pool.Close()
	logger.Info("connected to database")

	repo := document.NewPostgresRepository(pool)
	service := document.NewService(repo)
	handler := document.NewHandler(service, logger)

	mux.HandleFunc("POST /documents", handler.HandlerDocument)

	mux.HandleFunc("GET /documents", handler.HandlerGetAllDocuments)
	mux.HandleFunc("GET /documents/{id}", handler.HandlerGetDocumentByID)

	mux.HandleFunc("DELETE /documents/{id}", handler.HandlerGetDocumentByID)

	mux.HandleFunc("PUT /documents/{id}", handler.HandlerUpdateDocumentByID)

	mux.HandleFunc("PATCH /documents/{id}", handler.HandlerPatchDocumentByID)

	server := &http.Server{Addr: ":8080", Handler: loggingMiddleware(logger, mux)}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	logger.Info("Starting server on :8080")

	errCh := make(chan error, 1)

	go func() { errCh <- server.ListenAndServe() }()
	select {
	case <-ctx.Done():
		logger.Info("server stopping")

		shutdownCtx, cancel := context.WithTimeout(
			context.Background(),
			10*time.Second,
		)
		defer cancel()

		err := server.Shutdown(shutdownCtx)
		if err != nil {
			logger.Error("failed to shutdown server", "error", err)
			if err := server.Close(); err != nil {
				logger.Error("failed to close server connections", "error", err)
			}
		}
	case err := <-errCh:
		if err != nil && err != http.ErrServerClosed {
			logger.Error("server shotdown", "error", err)
			if err := server.Close(); err != nil {
				logger.Error("failed to close server connections", "error", err)
			}
		}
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

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (w *statusRecorder) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

func loggingMiddleware(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		recorder := &statusRecorder{
			ResponseWriter: w,
			status:         http.StatusOK,
		}

		next.ServeHTTP(recorder, r)

		out := time.Since(start)

		level := slog.LevelInfo
		if recorder.status >= 500 {
			level = slog.LevelError
		} else if recorder.status >= 400 {
			level = slog.LevelWarn
		}

		logger.Log(r.Context(), level, "http request",
			"method", r.Method,
			"path", r.URL.Path,
			"duration", out,
			"status", recorder.status,
		)
	})
}
