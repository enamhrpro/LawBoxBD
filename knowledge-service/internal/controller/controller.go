package controller

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"knowledge-service/internal/config"
	"knowledge-service/internal/model"
	"knowledge-service/internal/service"
)

type Controller struct {
	svc *service.Service
	cfg *config.Config
	log *zap.Logger
}

func New(svc *service.Service, cfg *config.Config, log *zap.Logger) *Controller {
	return &Controller{svc: svc, cfg: cfg, log: log}
}

func (c *Controller) Health(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"status": "ok", "service": "knowledge-service"})
}

func (c *Controller) CreateDocument(ctx *gin.Context) {
	var req model.CreateDocumentRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	doc, err := c.svc.CreateDocument(ctx.Request.Context(), &req)
	if err != nil {
		c.log.Error("CreateDocument failed", zap.Error(err))
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create document"})
		return
	}
	ctx.JSON(http.StatusCreated, doc)
}

func (c *Controller) GetDocument(ctx *gin.Context) {
	id := ctx.Param("id")
	doc, err := c.svc.GetDocument(ctx.Request.Context(), id)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get document"})
		return
	}
	if doc == nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "document not found"})
		return
	}
	ctx.JSON(http.StatusOK, doc)
}

func (c *Controller) ListDocuments(ctx *gin.Context) {
	var req model.DocumentListRequest
	if err := ctx.ShouldBindQuery(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	resp, err := c.svc.ListDocuments(ctx.Request.Context(), &req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list documents"})
		return
	}
	ctx.JSON(http.StatusOK, resp)
}

func (c *Controller) SubmitIngestionJob(ctx *gin.Context) {
	var req model.IngestionJobRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	job, err := c.svc.SubmitIngestionJob(ctx.Request.Context(), &req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusCreated, job)
}

func (c *Controller) GetIngestionJob(ctx *gin.Context) {
	id := ctx.Param("id")
	job, err := c.svc.GetIngestionJob(ctx.Request.Context(), id)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get job"})
		return
	}
	if job == nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "job not found"})
		return
	}
	ctx.JSON(http.StatusOK, job)
}

// UploadDocument accepts a multipart/form-data request containing a file plus
// document metadata. It saves the file, creates a document record, and
// automatically queues an ingestion job so the caller only needs one request.
func (c *Controller) UploadDocument(ctx *gin.Context) {
	fh, err := ctx.FormFile("file")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "file is required"})
		return
	}

	// Determine extension and map to ingestion source type
	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(fh.Filename), "."))
	sourceType := extToSourceType(ext)
	if sourceType == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("unsupported file type: .%s", ext)})
		return
	}

	// Save file to storage directory
	if err := os.MkdirAll(c.cfg.StorageDir, 0755); err != nil {
		c.log.Error("mkdir storage", zap.Error(err))
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "storage unavailable"})
		return
	}
	savedName := uuid.New().String() + "." + ext
	savedPath := filepath.Join(c.cfg.StorageDir, savedName)

	src, err := fh.Open()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "cannot open upload"})
		return
	}
	defer src.Close()

	dst, err := os.Create(savedPath)
	if err != nil {
		c.log.Error("create file", zap.Error(err))
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "cannot save file"})
		return
	}
	defer dst.Close()
	if _, err = io.Copy(dst, src); err != nil {
		c.log.Error("write file", zap.Error(err))
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "cannot write file"})
		return
	}
	dst.Close()

	// For plain-text files, read content directly as full_text
	var fullText *string
	if ext == "txt" || ext == "md" {
		raw, rerr := os.ReadFile(savedPath)
		if rerr == nil {
			s := string(raw)
			fullText = &s
		}
	}

	// Build document create request from form fields
	title := ctx.PostForm("title")
	if title == "" {
		title = fh.Filename
	}
	docType := ctx.PostForm("document_type")
	if docType == "" {
		docType = "statute"
	}
	lang := ctx.PostForm("language")
	if lang == "" {
		lang = "en"
	}
	lawName := ctx.PostForm("law_name")
	sectionNo := ctx.PostForm("section_no")
	summary := ctx.PostForm("summary")

	filename := fh.Filename
	req := &model.CreateDocumentRequest{
		Title:          title,
		DocumentType:   docType,
		Language:       lang,
		FullText:       fullText,
		SourceFilePath: &savedPath,
		SourceFilename: &filename,
	}
	if lawName != "" {
		req.LawName = &lawName
	}
	if sectionNo != "" {
		req.SectionNo = &sectionNo
	}
	if summary != "" {
		req.Summary = &summary
	}

	doc, err := c.svc.CreateDocument(ctx.Request.Context(), req)
	if err != nil {
		c.log.Error("create document from upload", zap.Error(err))
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create document"})
		return
	}

	// Auto-queue ingestion job
	job, err := c.svc.SubmitIngestionJob(ctx.Request.Context(), &model.IngestionJobRequest{
		DocumentID: doc.ID,
		SourceType: sourceType,
		SourcePath: savedPath,
	})
	if err != nil {
		c.log.Warn("auto-queue ingestion failed", zap.Error(err))
		// Still return the document — user can trigger manually
	}

	ctx.JSON(http.StatusCreated, gin.H{"document": doc, "job": job})
}

func extToSourceType(ext string) string {
	switch ext {
	case "pdf":
		return "pdf"
	case "doc", "docx":
		return "docx"
	case "txt":
		return "txt"
	case "md", "markdown":
		return "markdown"
	default:
		return ""
	}
}
