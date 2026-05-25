package controller

import (
	"errors"
	"net/http"

	"ai-assistant-service/internal/model"
	"ai-assistant-service/internal/service"

	"github.com/gin-gonic/gin"
)

type AssistantController struct {
	svc service.AssistantService
}

func NewAssistantController(svc service.AssistantService) *AssistantController {
	return &AssistantController{svc: svc}
}

// Ask handles POST /api/v1/ask
func (c *AssistantController) Ask(ctx *gin.Context) {
	var req model.AskRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	chamberID := ctx.GetString("chamber_id")
	userID := ctx.GetString("user_id")

	resp, err := c.svc.Ask(ctx.Request.Context(), chamberID, userID, req)
	if err != nil {
		c.handleError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, resp)
}

// SearchLaws handles POST /api/v1/search/laws
func (c *AssistantController) SearchLaws(ctx *gin.Context) {
	var req model.SearchRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := c.svc.SearchLaws(ctx.Request.Context(), req)
	if err != nil {
		c.handleError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, resp)
}

// ListConversations handles GET /api/v1/conversations
func (c *AssistantController) ListConversations(ctx *gin.Context) {
	userID := ctx.GetString("user_id")
	chamberID := ctx.GetString("chamber_id")
	if ctx.GetString("role") == "masteradmin" {
		chamberID = ""
	}

	var f model.ConversationFilter
	if err := ctx.ShouldBindQuery(&f); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	convs, total, err := c.svc.ListConversations(ctx.Request.Context(), userID, chamberID, f)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}
	f.Normalize()
	ctx.JSON(http.StatusOK, model.NewPagedResponse(convs, total, f.Page, f.Limit))
}

// GetConversation handles GET /api/v1/conversations/:id
func (c *AssistantController) GetConversation(ctx *gin.Context) {
	chamberID := ctx.GetString("chamber_id")
	id := ctx.Param("id")

	detail, err := c.svc.GetConversation(ctx.Request.Context(), chamberID, id)
	if err != nil {
		c.handleError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, detail)
}

// DeleteConversation handles DELETE /api/v1/conversations/:id
func (c *AssistantController) DeleteConversation(ctx *gin.Context) {
	chamberID := ctx.GetString("chamber_id")
	id := ctx.Param("id")

	if err := c.svc.DeleteConversation(ctx.Request.Context(), chamberID, id); err != nil {
		c.handleError(ctx, err)
		return
	}
	ctx.JSON(http.StatusNoContent, nil)
}

func (c *AssistantController) handleError(ctx *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrConversationNotFound):
		ctx.JSON(http.StatusNotFound, gin.H{"error": "conversation not found"})
	case errors.Is(err, service.ErrOpenAIRateLimit):
		ctx.JSON(http.StatusTooManyRequests, gin.H{"error": err.Error()})
	case errors.Is(err, service.ErrOpenAIUnavailable):
		ctx.JSON(http.StatusServiceUnavailable, gin.H{"error": err.Error()})
	default:
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
	}
}
