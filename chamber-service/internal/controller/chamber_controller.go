package controller

import (
	"errors"
	"net/http"
	"regexp"
	"strings"

	"chamber-service/internal/model"
	"chamber-service/internal/service"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

var reNonSlug = regexp.MustCompile(`[^a-z0-9-]+`)

func slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = reNonSlug.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	return s
}

type ChamberController struct {
	svc    service.ChamberService
	logger *zap.Logger
}

func NewChamberController(svc service.ChamberService, logger *zap.Logger) *ChamberController {
	return &ChamberController{svc: svc, logger: logger}
}

// POST /api/v1/chambers
func (c *ChamberController) Create(ctx *gin.Context) {
	var req model.CreateChamberRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Normalise slug: lowercase, only letters/digits/hyphens, no leading/trailing hyphens.
	req.Slug = slugify(req.Slug)
	if req.Slug == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "slug must contain at least one alphanumeric character"})
		return
	}

	chamber, err := c.svc.Create(ctx.Request.Context(), &req)
	if err != nil {
		if errors.Is(err, service.ErrSlugTaken) {
			ctx.JSON(http.StatusConflict, gin.H{"error": "chamber slug already taken"})
			return
		}
		c.logger.Error("create chamber failed", zap.Error(err))
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	ctx.JSON(http.StatusCreated, chamber)
}

// GET /api/v1/chambers
// masteradmin: returns all chambers
// other roles: returns only their own chamber (from JWT chamber_id)
func (c *ChamberController) List(ctx *gin.Context) {
	if ctx.GetString("user_role") != "masteradmin" {
		chamberID := ctx.GetString("chamber_id")
		if chamberID == "" {
			ctx.JSON(http.StatusOK, model.PagedResponse{Data: []*model.Chamber{}, Total: 0, Page: 1, Limit: 20})
			return
		}
		chamber, err := c.svc.GetByID(ctx.Request.Context(), chamberID)
		if err != nil {
			if errors.Is(err, service.ErrChamberNotFound) {
				ctx.JSON(http.StatusOK, model.PagedResponse{Data: []*model.Chamber{}, Total: 0, Page: 1, Limit: 20})
				return
			}
			c.logger.Error("get chamber failed", zap.Error(err))
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
			return
		}
		ctx.JSON(http.StatusOK, model.PagedResponse{Data: []*model.Chamber{chamber}, Total: 1, Page: 1, Limit: 20})
		return
	}

	var q model.PageQuery
	if err := ctx.ShouldBindQuery(&q); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	chambers, total, err := c.svc.List(ctx.Request.Context(), &q)
	if err != nil {
		c.logger.Error("list chambers failed", zap.Error(err))
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	ctx.JSON(http.StatusOK, model.PagedResponse{
		Data:  chambers,
		Total: total,
		Page:  q.Page,
		Limit: q.Limit,
	})
}

// GET /api/v1/chambers/:id
func (c *ChamberController) Get(ctx *gin.Context) {
	chamber, err := c.svc.GetByID(ctx.Request.Context(), ctx.Param("id"))
	if err != nil {
		if errors.Is(err, service.ErrChamberNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "chamber not found"})
			return
		}
		c.logger.Error("get chamber failed", zap.Error(err))
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	ctx.JSON(http.StatusOK, chamber)
}

// PUT /api/v1/chambers/:id
func (c *ChamberController) Update(ctx *gin.Context) {
	var req model.UpdateChamberRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	chamber, err := c.svc.Update(ctx.Request.Context(), ctx.Param("id"), &req)
	if err != nil {
		if errors.Is(err, service.ErrChamberNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "chamber not found"})
			return
		}
		c.logger.Error("update chamber failed", zap.Error(err))
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	ctx.JSON(http.StatusOK, chamber)
}

// POST /api/v1/chambers/setup — self-service onboarding for new registrants
func (c *ChamberController) Setup(ctx *gin.Context) {
	var req model.SetupChamberRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := ctx.GetString("user_id")
	userRole := ctx.GetString("user_role")

	chamber, err := c.svc.Setup(ctx.Request.Context(), userID, req.Email, req.AdminName, userRole, &req)
	if err != nil {
		c.logger.Error("setup chamber failed", zap.Error(err))
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	ctx.JSON(http.StatusCreated, chamber)
}

// DELETE /api/v1/chambers/:id
func (c *ChamberController) Delete(ctx *gin.Context) {
	err := c.svc.Delete(ctx.Request.Context(), ctx.Param("id"))
	if err != nil {
		if errors.Is(err, service.ErrChamberNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "chamber not found"})
			return
		}
		c.logger.Error("delete chamber failed", zap.Error(err))
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "chamber deleted"})
}
