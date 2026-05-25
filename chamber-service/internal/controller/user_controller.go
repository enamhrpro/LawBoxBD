package controller

import (
	"errors"
	"net/http"

	"chamber-service/internal/model"
	"chamber-service/internal/service"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type UserController struct {
	svc    service.UserService
	logger *zap.Logger
}

func NewUserController(svc service.UserService, logger *zap.Logger) *UserController {
	return &UserController{svc: svc, logger: logger}
}

// POST /api/v1/chambers/:chamber_id/users
func (c *UserController) Add(ctx *gin.Context) {
	var req model.CreateUserRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, err := c.svc.AddUser(ctx.Request.Context(), ctx.Param("id"), &req)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrChamberNotFound):
			ctx.JSON(http.StatusNotFound, gin.H{"error": "chamber not found"})
		case errors.Is(err, service.ErrEmailTaken):
			ctx.JSON(http.StatusConflict, gin.H{"error": "email already registered in this chamber"})
		default:
			c.logger.Error("add user failed", zap.Error(err))
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		}
		return
	}

	ctx.JSON(http.StatusCreated, user)
}

// GET /api/v1/chambers/:chamber_id/users
func (c *UserController) List(ctx *gin.Context) {
	var q model.PageQuery
	if err := ctx.ShouldBindQuery(&q); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	users, total, err := c.svc.ListUsers(ctx.Request.Context(), ctx.Param("id"), &q)
	if err != nil {
		c.logger.Error("list users failed", zap.Error(err))
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	ctx.JSON(http.StatusOK, model.PagedResponse{
		Data:  users,
		Total: total,
		Page:  q.Page,
		Limit: q.Limit,
	})
}

// GET /api/v1/chambers/:chamber_id/users/:user_id
func (c *UserController) Get(ctx *gin.Context) {
	user, err := c.svc.GetUser(ctx.Request.Context(), ctx.Param("id"), ctx.Param("user_id"))
	if err != nil {
		if errors.Is(err, service.ErrUserNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
			return
		}
		c.logger.Error("get user failed", zap.Error(err))
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	ctx.JSON(http.StatusOK, user)
}

// PUT /api/v1/chambers/:chamber_id/users/:user_id
func (c *UserController) Update(ctx *gin.Context) {
	var req model.UpdateUserRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, err := c.svc.UpdateUser(ctx.Request.Context(), ctx.Param("id"), ctx.Param("user_id"), &req)
	if err != nil {
		if errors.Is(err, service.ErrUserNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
			return
		}
		c.logger.Error("update user failed", zap.Error(err))
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	ctx.JSON(http.StatusOK, user)
}

// DELETE /api/v1/chambers/:chamber_id/users/:user_id
func (c *UserController) Remove(ctx *gin.Context) {
	err := c.svc.RemoveUser(ctx.Request.Context(), ctx.Param("id"), ctx.Param("user_id"))
	if err != nil {
		if errors.Is(err, service.ErrUserNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
			return
		}
		c.logger.Error("remove user failed", zap.Error(err))
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "user removed"})
}
