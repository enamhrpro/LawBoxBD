package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"document-service/internal/db"
	"document-service/internal/model"
)

var ErrNotFound = errors.New("document not found")

type DocumentRepository interface {
	Create(ctx context.Context, doc *model.Document) error
	FindByID(ctx context.Context, id, chamberID string) (*model.Document, error)
	List(ctx context.Context, chamberID string, f model.DocumentFilter) ([]*model.Document, int, error)
	Delete(ctx context.Context, id, chamberID string) error
}

type documentRepo struct {
	q db.Querier
}

func NewDocumentRepository(q db.Querier) DocumentRepository {
	return &documentRepo{q: q}
}

const docCols = `id, chamber_id, case_id, name, template_name, content, file_path,
	mime_type, size_bytes, source, created_by, created_at, updated_at`

func scanDoc(row interface {
	Scan(...interface{}) error
}) (*model.Document, error) {
	var d model.Document
	err := row.Scan(
		&d.ID, &d.ChamberID, &d.CaseID, &d.Name, &d.TemplateName,
		&d.Content, &d.FilePath, &d.MimeType, &d.SizeBytes, &d.Source,
		&d.CreatedBy, &d.CreatedAt, &d.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &d, nil
}

func (r *documentRepo) Create(ctx context.Context, doc *model.Document) error {
	_, err := r.q.ExecContext(ctx,
		`INSERT INTO documents
		 (id, chamber_id, case_id, name, template_name, content, file_path, mime_type, size_bytes, source, created_by)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`,
		doc.ID, doc.ChamberID, doc.CaseID, doc.Name, doc.TemplateName,
		doc.Content, doc.FilePath, doc.MimeType, doc.SizeBytes, doc.Source, doc.CreatedBy,
	)
	return err
}

func (r *documentRepo) FindByID(ctx context.Context, id, chamberID string) (*model.Document, error) {
	var qb queryBuilder
	qb.Add("id = ?", id)
	if chamberID != "" {
		qb.Add("chamber_id = ?", chamberID)
	}
	row := r.q.QueryRowContext(ctx,
		fmt.Sprintf("SELECT %s FROM documents %s", docCols, qb.Where()),
		qb.Args()...,
	)
	doc, err := scanDoc(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return doc, err
}

func (r *documentRepo) List(ctx context.Context, chamberID string, f model.DocumentFilter) ([]*model.Document, int, error) {
	f.Normalize()
	var qb queryBuilder
	if chamberID != "" {
		qb.Add("chamber_id = ?", chamberID)
	}
	if f.CaseID != "" {
		qb.Add("case_id = ?", f.CaseID)
	}
	if f.Source != "" {
		qb.Add("source = ?", f.Source)
	}
	if f.MimeType != "" {
		qb.Add("mime_type = ?", f.MimeType)
	}
	if f.Search != "" {
		qb.Add("name ILIKE ?", "%"+f.Search+"%")
	}

	var total int
	err := r.q.QueryRowContext(ctx,
		fmt.Sprintf("SELECT COUNT(*) FROM documents %s", qb.Where()),
		qb.Args()...,
	).Scan(&total)
	if err != nil {
		return nil, 0, err
	}
	if total == 0 {
		return []*model.Document{}, 0, nil
	}

	limitIdx := qb.NextIdx()
	offsetIdx := limitIdx + 1
	rows, err := r.q.QueryContext(ctx,
		fmt.Sprintf("SELECT %s FROM documents %s ORDER BY created_at DESC LIMIT $%d OFFSET $%d",
			docCols, qb.Where(), limitIdx, offsetIdx),
		append(qb.Args(), f.Limit, f.Offset())...,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var docs []*model.Document
	for rows.Next() {
		d, err := scanDoc(rows)
		if err != nil {
			return nil, 0, err
		}
		docs = append(docs, d)
	}
	return docs, total, rows.Err()
}

func (r *documentRepo) Delete(ctx context.Context, id, chamberID string) error {
	var qb queryBuilder
	qb.Add("id = ?", id)
	if chamberID != "" {
		qb.Add("chamber_id = ?", chamberID)
	}
	res, err := r.q.ExecContext(ctx,
		fmt.Sprintf("DELETE FROM documents %s", qb.Where()),
		qb.Args()...,
	)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}
