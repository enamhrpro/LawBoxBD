package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"knowledge-service/internal/model"
)

type Repository struct {
	db *sql.DB
}

func New(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateDocument(ctx context.Context, req *model.CreateDocumentRequest) (*model.LegalDocument, error) {
	doc := &model.LegalDocument{
		ID:             uuid.New().String(),
		ChamberID:      req.ChamberID,
		DocumentType:   req.DocumentType,
		JurisdictionID: req.JurisdictionID,
		CourtID:        req.CourtID,
		CategoryID:     req.CategoryID,
		Title:          req.Title,
		LawName:        req.LawName,
		ActNumber:      req.ActNumber,
		SectionNo:      req.SectionNo,
		IssueDate:      req.IssueDate,
		EffectiveDate:  req.EffectiveDate,
		Language:       req.Language,
		Status:         "active",
		FullText:       req.FullText,
		Summary:        req.Summary,
		Keywords:       req.Keywords,
		SourceFilePath: req.SourceFilePath,
		SourceFilename: req.SourceFilename,
		IsIndexed:      false,
		ChunkCount:     0,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	_, err := r.db.ExecContext(ctx, `
		INSERT INTO legal_documents
			(id, chamber_id, document_type, jurisdiction_id, court_id, category_id,
			 title, law_name, act_number, section_no, issue_date, effective_date,
			 language, status, full_text, summary, keywords,
			 source_file_path, source_filename, is_indexed, chunk_count, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22,$23)`,
		doc.ID, doc.ChamberID, doc.DocumentType, doc.JurisdictionID, doc.CourtID, doc.CategoryID,
		doc.Title, doc.LawName, doc.ActNumber, doc.SectionNo, doc.IssueDate, doc.EffectiveDate,
		doc.Language, doc.Status, doc.FullText, doc.Summary, keywordsToArray(doc.Keywords),
		doc.SourceFilePath, doc.SourceFilename, doc.IsIndexed, doc.ChunkCount,
		doc.CreatedAt, doc.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("insert document: %w", err)
	}
	return doc, nil
}

func (r *Repository) GetDocument(ctx context.Context, id string) (*model.LegalDocument, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, chamber_id, document_type, jurisdiction_id, court_id, category_id,
		       title, law_name, act_number, section_no, issue_date, effective_date,
		       language, status, summary, is_indexed, indexed_at, chunk_count, embedding_model,
		       source_file_path, source_filename, created_at, updated_at
		FROM legal_documents WHERE id = $1`, id)

	doc := &model.LegalDocument{}
	err := row.Scan(
		&doc.ID, &doc.ChamberID, &doc.DocumentType, &doc.JurisdictionID, &doc.CourtID, &doc.CategoryID,
		&doc.Title, &doc.LawName, &doc.ActNumber, &doc.SectionNo, &doc.IssueDate, &doc.EffectiveDate,
		&doc.Language, &doc.Status, &doc.Summary, &doc.IsIndexed, &doc.IndexedAt, &doc.ChunkCount, &doc.EmbeddingModel,
		&doc.SourceFilePath, &doc.SourceFilename, &doc.CreatedAt, &doc.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return doc, err
}

func (r *Repository) ListDocuments(ctx context.Context, req *model.DocumentListRequest) ([]*model.LegalDocument, int, error) {
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 || req.PageSize > 100 {
		req.PageSize = 20
	}

	where := []string{"1=1"}
	args := []interface{}{}
	n := 1

	if req.ChamberID != nil {
		where = append(where, fmt.Sprintf("(chamber_id = $%d OR chamber_id IS NULL)", n))
		args = append(args, *req.ChamberID)
		n++
	}
	if req.DocumentType != nil {
		where = append(where, fmt.Sprintf("document_type = $%d", n))
		args = append(args, *req.DocumentType)
		n++
	}
	if req.Language != nil {
		where = append(where, fmt.Sprintf("language = $%d", n))
		args = append(args, *req.Language)
		n++
	}
	if req.IsIndexed != nil {
		where = append(where, fmt.Sprintf("is_indexed = $%d", n))
		args = append(args, *req.IsIndexed)
		n++
	}
	if req.Query != nil && *req.Query != "" {
		where = append(where, fmt.Sprintf("to_tsvector('english', title || ' ' || COALESCE(law_name,'')) @@ plainto_tsquery($%d)", n))
		args = append(args, *req.Query)
		n++
	}

	clause := strings.Join(where, " AND ")

	var total int
	err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM legal_documents WHERE "+clause, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	offset := (req.Page - 1) * req.PageSize
	args = append(args, req.PageSize, offset)
	rows, err := r.db.QueryContext(ctx, fmt.Sprintf(`
		SELECT id, chamber_id, document_type, jurisdiction_id, title, law_name, section_no,
		       issue_date, language, status, is_indexed, chunk_count, created_at, updated_at
		FROM legal_documents WHERE %s
		ORDER BY created_at DESC LIMIT $%d OFFSET $%d`, clause, n, n+1), args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	docs := make([]*model.LegalDocument, 0)
	for rows.Next() {
		doc := &model.LegalDocument{}
		if err := rows.Scan(
			&doc.ID, &doc.ChamberID, &doc.DocumentType, &doc.JurisdictionID, &doc.Title, &doc.LawName,
			&doc.SectionNo, &doc.IssueDate, &doc.Language, &doc.Status, &doc.IsIndexed, &doc.ChunkCount,
			&doc.CreatedAt, &doc.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		docs = append(docs, doc)
	}
	return docs, total, nil
}

func (r *Repository) MarkIndexed(ctx context.Context, id string, chunkCount int, model string) error {
	now := time.Now()
	_, err := r.db.ExecContext(ctx,
		`UPDATE legal_documents SET is_indexed=$1, indexed_at=$2, chunk_count=$3, embedding_model=$4, updated_at=$5 WHERE id=$6`,
		true, now, chunkCount, model, now, id)
	return err
}

func (r *Repository) CreateIngestionJob(ctx context.Context, req *model.IngestionJobRequest) (*model.IngestionJob, error) {
	job := &model.IngestionJob{
		ID:         uuid.New().String(),
		DocumentID: &req.DocumentID,
		Status:     "pending",
		SourceType: req.SourceType,
		SourcePath: req.SourcePath,
		CreatedAt:  time.Now(),
	}
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO ingestion_jobs (id, document_id, status, source_type, source_path, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6)`,
		job.ID, job.DocumentID, job.Status, job.SourceType, job.SourcePath, job.CreatedAt)
	return job, err
}

func (r *Repository) GetIngestionJob(ctx context.Context, id string) (*model.IngestionJob, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT id, document_id, status, source_type, source_path, error_msg, started_at, completed_at, created_at
		 FROM ingestion_jobs WHERE id = $1`, id)
	j := &model.IngestionJob{}
	err := row.Scan(&j.ID, &j.DocumentID, &j.Status, &j.SourceType, &j.SourcePath,
		&j.ErrorMsg, &j.StartedAt, &j.CompletedAt, &j.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return j, err
}

// PendingJob is a denormalised view of ingestion_jobs JOIN legal_documents,
// with all fields the processor needs to extract text and call rag-service.
type PendingJob struct {
	ID           string
	DocumentID   string
	SourceType   string
	SourcePath   string
	Title        string
	LawName      string
	SectionNo    string
	Filename     string
	Language     string
	DocumentType string
}

// GetPendingJobs fetches up to `limit` pending jobs and atomically marks them
// as "processing" so concurrent instances don't double-process.
func (r *Repository) GetPendingJobs(ctx context.Context, limit int) ([]*PendingJob, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback() //nolint:errcheck

	rows, err := tx.QueryContext(ctx, `
		SELECT j.id, j.document_id, j.source_type, j.source_path,
		       d.title,
		       COALESCE(d.law_name, '')         AS law_name,
		       COALESCE(d.section_no, '')        AS section_no,
		       COALESCE(d.source_filename, '')   AS filename,
		       d.language,
		       d.document_type
		FROM ingestion_jobs j
		JOIN legal_documents d ON d.id = j.document_id
		WHERE j.status = 'pending'
		ORDER BY j.created_at ASC
		LIMIT $1
		FOR UPDATE OF j SKIP LOCKED`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var jobs []*PendingJob
	var ids []interface{}
	for rows.Next() {
		j := &PendingJob{}
		if err := rows.Scan(&j.ID, &j.DocumentID, &j.SourceType, &j.SourcePath,
			&j.Title, &j.LawName, &j.SectionNo, &j.Filename, &j.Language, &j.DocumentType); err != nil {
			return nil, err
		}
		jobs = append(jobs, j)
		ids = append(ids, j.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Mark all fetched jobs as "processing" inside the same transaction
	for _, id := range ids {
		if _, err := tx.ExecContext(ctx,
			`UPDATE ingestion_jobs SET status='processing', started_at=now() WHERE id=$1`, id); err != nil {
			return nil, err
		}
	}

	return jobs, tx.Commit()
}

// UpdateJobStatus sets status and optional error message, recording completed_at when done/failed.
func (r *Repository) UpdateJobStatus(ctx context.Context, id, status, errMsg string) error {
	if status == "completed" || status == "failed" {
		_, err := r.db.ExecContext(ctx,
			`UPDATE ingestion_jobs SET status=$1, error_msg=NULLIF($2,''), completed_at=now() WHERE id=$3`,
			status, errMsg, id)
		return err
	}
	_, err := r.db.ExecContext(ctx,
		`UPDATE ingestion_jobs SET status=$1, error_msg=NULLIF($2,'') WHERE id=$3`,
		status, errMsg, id)
	return err
}

func keywordsToArray(kw []string) string {
	if len(kw) == 0 {
		return "{}"
	}
	return "{" + strings.Join(kw, ",") + "}"
}
