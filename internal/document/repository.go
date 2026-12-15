package document

import (
	"context"
	"errors"
	"sync"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type MemoryRepository struct { // MemoryRepository is an in-memory implementation of the Repository interface.
	documents map[uuid.UUID]Document
	mx        sync.RWMutex
}

type PostgresRepository struct { // PostgresRepository is a PostgreSQL implementation of the Repository interface
	db  *pgxpool.Pool
	ctx context.Context
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		documents: make(map[uuid.UUID]Document),
	}
}

func NewPostgresRepository(db *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{
		db:  db,
		ctx: context.Background(),
	}
}

func (r *MemoryRepository) Save(doc Document) error {
	return r.SaveContext(context.Background(), doc)
}

func (r *MemoryRepository) SaveContext(ctx context.Context, doc Document) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	r.mx.Lock()
	defer r.mx.Unlock()

	r.documents[doc.ID] = doc

	return nil
}

func (r *MemoryRepository) GetByID(id uuid.UUID) (Document, error) {
	return r.GetByIDContext(context.Background(), id)
}

func (r *MemoryRepository) GetByIDContext(ctx context.Context, id uuid.UUID) (Document, error) {
	if err := ctx.Err(); err != nil {
		return Document{}, err
	}

	r.mx.RLock()
	defer r.mx.RUnlock()

	if doc, ok := r.documents[id]; ok {
		return doc, nil
	}

	return Document{}, errors.New("document not found")
}

func (r *MemoryRepository) GetAll() ([]Document, error) {
	return r.GetAllContext(context.Background())
}

func (r *MemoryRepository) GetAllContext(ctx context.Context) ([]Document, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	r.mx.RLock()
	defer r.mx.RUnlock()

	docs := make([]Document, 0, len(r.documents))
	for _, doc := range r.documents {
		docs = append(docs, doc)
	}

	return docs, nil
}

func (r *MemoryRepository) DeleteByID(id uuid.UUID) error {
	return r.DeleteByIDContext(context.Background(), id)
}

func (r *MemoryRepository) DeleteByIDContext(ctx context.Context, id uuid.UUID) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	r.mx.Lock()
	defer r.mx.Unlock()

	if _, ok := r.documents[id]; ok {
		delete(r.documents, id)
		return nil
	}

	return errors.New("document not found")
}

func (r *MemoryRepository) UpdateByID(id uuid.UUID, title string, content string) (Document, error) {
	return r.UpdateByIDContext(context.Background(), id, title, content)
}

func (r *MemoryRepository) UpdateByIDContext(ctx context.Context, id uuid.UUID, title string, content string) (Document, error) {
	if err := ctx.Err(); err != nil {
		return Document{}, err
	}

	r.mx.Lock()
	defer r.mx.Unlock()

	if doc, ok := r.documents[id]; ok {
		doc.Title = title
		doc.Content = content

		r.documents[id] = doc
		return doc, nil
	}

	return Document{}, errors.New("document not found")
}

func (r *MemoryRepository) PatchByID(id uuid.UUID, title *string, content *string) (Document, error) {
	return r.PatchByIDContext(context.Background(), id, title, content)
}

func (r *MemoryRepository) PatchByIDContext(ctx context.Context, id uuid.UUID, title *string, content *string) (Document, error) {
	if err := ctx.Err(); err != nil {
		return Document{}, err
	}

	r.mx.Lock()
	defer r.mx.Unlock()

	if doc, ok := r.documents[id]; ok {
		if title != nil {
			doc.Title = *title
		}
		if content != nil {
			doc.Content = *content
		}

		r.documents[id] = doc
		return doc, nil
	}

	return Document{}, errors.New("document not found")
}

func (r *PostgresRepository) Save(doc Document) error {
	return r.SaveContext(r.ctx, doc)
}

func (r *PostgresRepository) SaveContext(ctx context.Context, doc Document) error {
	query := `INSERT INTO documents (id, title, content) VALUES ($1, $2, $3)`

	_, err := r.db.Exec(ctx, query,
		doc.ID,
		doc.Title,
		doc.Content,
	)

	return err
}

func (r *PostgresRepository) GetByID(id uuid.UUID) (Document, error) {
	return r.GetByIDContext(r.ctx, id)
}

func (r *PostgresRepository) GetByIDContext(ctx context.Context, id uuid.UUID) (Document, error) {
	query := `SELECT id, title, content
	FROM documents
	WHERE id = $1`

	var doc Document
	err := r.db.QueryRow(ctx, query, id).Scan(
		&doc.ID,
		&doc.Title,
		&doc.Content,
	)
	if err != nil {
		return Document{}, err
	}

	return doc, nil
}

func (r *PostgresRepository) GetAll() ([]Document, error) {
	return r.GetAllContext(r.ctx)
}

func (r *PostgresRepository) GetAllContext(ctx context.Context) ([]Document, error) {
	query := `SELECT id, title, content
	FROM documents`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	docs := make([]Document, 0)
	for rows.Next() {
		var doc Document
		if err := rows.Scan(&doc.ID, &doc.Title, &doc.Content); err != nil {
			return nil, err
		}
		docs = append(docs, doc)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return docs, nil
}

func (r *PostgresRepository) DeleteByID(id uuid.UUID) error {
	return r.DeleteByIDContext(r.ctx, id)
}

func (r *PostgresRepository) DeleteByIDContext(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM documents WHERE id = $1`

	tag, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errors.New("document not found")
	}

	return nil
}

func (r *PostgresRepository) UpdateByID(id uuid.UUID, title string, content string) (Document, error) {
	return r.UpdateByIDContext(r.ctx, id, title, content)
}

func (r *PostgresRepository) UpdateByIDContext(ctx context.Context, id uuid.UUID, title string, content string) (Document, error) {
	query := `UPDATE documents
	SET title = $2, content = $3
	WHERE id = $1
	RETURNING id,title,content`

	var doc Document
	err := r.db.QueryRow(ctx, query, id, title, content).Scan(
		&doc.ID,
		&doc.Title,
		&doc.Content,
	)

	if err != nil {
		return Document{}, err
	}

	return doc, nil
}

func (r *PostgresRepository) PatchByID(id uuid.UUID, title *string, content *string) (Document, error) {
	return r.PatchByIDContext(r.ctx, id, title, content)
}

func (r *PostgresRepository) PatchByIDContext(ctx context.Context, id uuid.UUID, title *string, content *string) (Document, error) {
	query := `UPDATE documents
	SET title = COALESCE($2,title), content = COALESCE($3,content)
	WHERE id = $1
	RETURNING id,title,content`

	var doc Document

	err := r.db.QueryRow(ctx, query, id, title, content).Scan(
		&doc.ID,
		&doc.Title,
		&doc.Content,
	)

	if err != nil {
		return Document{}, err
	}

	return doc, nil
}
