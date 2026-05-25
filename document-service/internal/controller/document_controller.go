package controller

import (
	"errors"
	"net/http"

	"document-service/internal/model"
	"document-service/internal/service"

	"github.com/gin-gonic/gin"
)

type DocumentController struct {
	svc service.DocumentService
}

func NewDocumentController(svc service.DocumentService) *DocumentController {
	return &DocumentController{svc: svc}
}

func (c *DocumentController) List(ctx *gin.Context) {
	chamberID := ctx.Param("chamberID")
	if ctx.GetString("role") == "masteradmin" {
		chamberID = ""
	}

	var f model.DocumentFilter
	if err := ctx.ShouldBindQuery(&f); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	docs, total, err := c.svc.List(ctx.Request.Context(), chamberID, f)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}
	f.Normalize()
	ctx.JSON(http.StatusOK, model.NewPagedResponse(docs, total, f.Page, f.Limit))
}

func (c *DocumentController) Generate(ctx *gin.Context) {
	var req model.GenerateRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	chamberID := ctx.Param("chamberID")
	userID := ctx.GetString("user_id")

	doc, err := c.svc.Generate(ctx.Request.Context(), chamberID, userID, req)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrTemplateNotFound):
			ctx.JSON(http.StatusNotFound, gin.H{"error": "template not found"})
		case errors.Is(err, service.ErrMissingRequiredVars):
			ctx.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		default:
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		}
		return
	}
	ctx.JSON(http.StatusCreated, doc)
}

func (c *DocumentController) Upload(ctx *gin.Context) {
	var meta model.UploadMeta
	if err := ctx.ShouldBind(&meta); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	fh, err := ctx.FormFile("file")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "file is required"})
		return
	}

	chamberID := ctx.Param("chamberID")
	userID := ctx.GetString("user_id")

	doc, err := c.svc.Upload(ctx.Request.Context(), chamberID, userID, meta, fh)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}
	ctx.JSON(http.StatusCreated, doc)
}

func (c *DocumentController) GetByID(ctx *gin.Context) {
	chamberID := ctx.Param("chamberID")
	id := ctx.Param("id")

	doc, err := c.svc.GetByID(ctx.Request.Context(), chamberID, id)
	if err != nil {
		if errors.Is(err, service.ErrDocumentNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "document not found"})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}
	ctx.JSON(http.StatusOK, doc)
}

func (c *DocumentController) Download(ctx *gin.Context) {
	chamberID := ctx.Param("chamberID")
	id := ctx.Param("id")

	doc, rc, err := c.svc.Download(ctx.Request.Context(), chamberID, id)
	if err != nil {
		if errors.Is(err, service.ErrDocumentNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "document not found"})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}
	defer rc.Close()

	ctx.Header("Content-Disposition", `attachment; filename="`+doc.Name+`"`)
	ctx.DataFromReader(http.StatusOK, doc.SizeBytes, doc.MimeType, rc, nil)
}

func (c *DocumentController) DownloadPDF(ctx *gin.Context) {
	chamberID := ctx.Param("chamberID")
	id := ctx.Param("id")

	doc, reader, err := c.svc.GeneratePDF(ctx.Request.Context(), chamberID, id)
	if err != nil {
		if errors.Is(err, service.ErrDocumentNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "document not found"})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "pdf generation failed"})
		return
	}

	ctx.Header("Content-Disposition", `attachment; filename="`+doc.Name+`.pdf"`)
	ctx.DataFromReader(http.StatusOK, -1, "application/pdf", reader, nil)
}

func (c *DocumentController) Delete(ctx *gin.Context) {
	chamberID := ctx.Param("chamberID")
	id := ctx.Param("id")

	if err := c.svc.Delete(ctx.Request.Context(), chamberID, id); err != nil {
		if errors.Is(err, service.ErrDocumentNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "document not found"})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}
	ctx.JSON(http.StatusNoContent, nil)
}
