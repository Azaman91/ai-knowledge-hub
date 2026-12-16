package document

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/google/uuid"
)

type Document struct { // Document represents a document with an ID, title, and content.
	ID      uuid.UUID `json:"id"`
	Title   string    `json:"title"`
	Content string    `json:"content"`
}

type Handler struct { // Handler provides HTTP handlers for document-related operations.
	service *Service
	logger  *slog.Logger
}

type PatchDocumentRequest struct { // PatchDocumentRequest represents the request body for patching a document.
	Title   *string `json:"title"`
	Content *string `json:"content"`
}

func NewHandler(service *Service, log *slog.Logger) *Handler {
	return &Handler{service: service, logger: log}
}

// HandlerDocument handles the HTTP request for creating a new document.
func (h *Handler) HandlerDocument(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var doc Document

	if err := json.NewDecoder(r.Body).Decode(&doc); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	createdDoc, err := h.service.CreateDocument(ctx, doc.Title, doc.Content)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	writeJSONResponse(w, http.StatusCreated, createdDoc)
}

func (h *Handler) HandlerGetAllDocuments(w http.ResponseWriter, r *http.Request) {
	docs, err := h.service.GetAllDocuments(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	writeJSONResponse(w, http.StatusOK, docs)
}

func (h *Handler) HandlerGetDocumentByID(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		http.Error(w, "Invalid document ID", http.StatusBadRequest)
		return
	}

	doc, err := h.service.GetDocumentByID(r.Context(), id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(doc)
}

func (h *Handler) HandlerDeleteDocumentByID(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		http.Error(w, "Invalid document ID", http.StatusBadRequest)
		return
	}

	err = h.service.DeleteDocumentByID(r.Context(), id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	writeJSONResponse(w, http.StatusNoContent, nil)
}

func (h *Handler) HandlerUpdateDocumentByID(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		http.Error(w, "Invalid document ID", http.StatusBadRequest)
		return
	}

	var doc Document

	if err := json.NewDecoder(r.Body).Decode(&doc); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	updatedDoc, err := h.service.UpdateDocument(r.Context(), id, doc.Title, doc.Content)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	writeJSONResponse(w, http.StatusOK, updatedDoc)
}

func (h *Handler) HandlerPatchDocumentByID(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		http.Error(w, "Invalid document ID", http.StatusBadRequest)
		return
	}

	var doc PatchDocumentRequest

	if err := json.NewDecoder(r.Body).Decode(&doc); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if doc.Title == nil && doc.Content == nil {
		http.Error(w, "At least one field (title or content) must be provided for patching", http.StatusBadRequest)
		return
	}

	updatedDoc, err := h.service.PatchDocumentByID(r.Context(), id, doc.Title, doc.Content)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	writeJSONResponse(w, http.StatusOK, updatedDoc)
}

func writeJSONResponse(w http.ResponseWriter, statusCode int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}
