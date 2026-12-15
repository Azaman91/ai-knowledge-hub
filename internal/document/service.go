package document

import (
	"context"
	"errors"

	"github.com/google/uuid"
)

type Service struct { // Service provides methods to manage documents.
	repo Repository
}

type Repository interface { // Repository defines the methods for interacting with the document storage.
	SaveContext(ctx context.Context, doc Document) error
	GetByIDContext(ctx context.Context, id uuid.UUID) (Document, error)
	GetAllContext(ctx context.Context) ([]Document, error)
	DeleteByIDContext(ctx context.Context, id uuid.UUID) error
	UpdateByIDContext(ctx context.Context, id uuid.UUID, title string, content string) (Document, error)
	PatchByIDContext(ctx context.Context, id uuid.UUID, title *string, content *string) (Document, error)
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) CreateDocument(ctx context.Context, title string, content string) (Document, error) {
	if title == "" {
		return Document{}, errors.New("title is required")
	}

	id := uuid.New() // Generate a new UUID for the document

	doc := Document{
		ID:      id,
		Title:   title,
		Content: content,
	}

	err := s.repo.SaveContext(ctx, doc)
	if err != nil {
		return Document{}, err
	}

	return doc, nil
}

func (s *Service) GetDocumentByID(ctx context.Context, id uuid.UUID) (Document, error) {
	return s.repo.GetByIDContext(ctx, id)
}

func (s *Service) GetAllDocuments(ctx context.Context) ([]Document, error) {
	return s.repo.GetAllContext(ctx)
}

func (s *Service) DeleteDocumentByID(ctx context.Context, id uuid.UUID) error {
	return s.repo.DeleteByIDContext(ctx, id)
}

func (s *Service) UpdateDocument(ctx context.Context, id uuid.UUID, title string, content string) (Document, error) {
	return s.repo.UpdateByIDContext(ctx, id, title, content)
}

func (s *Service) PatchDocumentByID(ctx context.Context, id uuid.UUID, title *string, content *string) (Document, error) {
	return s.repo.PatchByIDContext(ctx, id, title, content)
}
