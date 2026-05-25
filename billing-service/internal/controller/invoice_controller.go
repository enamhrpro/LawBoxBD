package controller

import (
	"errors"
	"net/http"

	"billing-service/internal/model"
	"billing-service/internal/service"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type InvoiceController struct {
	svc    service.InvoiceService
	logger *zap.Logger
}

func NewInvoiceController(svc service.InvoiceService, logger *zap.Logger) *InvoiceController {
	return &InvoiceController{svc: svc, logger: logger}
}

// POST /api/v1/invoices
func (c *InvoiceController) Create(ctx *gin.Context) {
	var req model.CreateInvoiceRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	inv, err := c.svc.Create(ctx.Request.Context(), ctx.GetString("chamber_id"), ctx.GetString("user_id"), &req)
	if err != nil {
		c.logger.Error("create invoice", zap.Error(err))
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	ctx.JSON(http.StatusCreated, inv)
}

// GET /api/v1/invoices/:id
func (c *InvoiceController) Get(ctx *gin.Context) {
	chamberID := ctx.GetString("chamber_id")
	if ctx.GetString("user_role") == "masteradmin" {
		chamberID = ""
	}

	detail, err := c.svc.GetByID(ctx.Request.Context(), ctx.Param("id"), chamberID)
	if err != nil {
		if errors.Is(err, service.ErrInvoiceNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "invoice not found"})
			return
		}
		c.logger.Error("get invoice", zap.Error(err))
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	ctx.JSON(http.StatusOK, detail)
}

// GET /api/v1/invoices?status=unpaid&client_id=x&date_from=2024-01-01&page=1&limit=20
func (c *InvoiceController) List(ctx *gin.Context) {
	var f model.InvoiceFilter
	if err := ctx.ShouldBindQuery(&f); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if ctx.GetString("user_role") != "masteradmin" {
		f.ChamberID = ctx.GetString("chamber_id")
	}

	invs, total, err := c.svc.List(ctx.Request.Context(), &f)
	if err != nil {
		c.logger.Error("list invoices", zap.Error(err))
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	ctx.JSON(http.StatusOK, model.PagedResponse{Data: invs, Total: total, Page: f.Page, Limit: f.Limit})
}

// GET /api/v1/invoices/stats
func (c *InvoiceController) Stats(ctx *gin.Context) {
	role := ctx.GetString("user_role")
	chamberID := ctx.GetString("chamber_id")

	if role == "masteradmin" {
		if qc := ctx.Query("chamber_id"); qc != "" {
			chamberID = qc
		} else {
			chamberID = "*" // aggregate all chambers
		}
	}

	stats, err := c.svc.Stats(ctx.Request.Context(), chamberID)
	if err != nil {
		c.logger.Error("invoice stats", zap.Error(err))
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	ctx.JSON(http.StatusOK, stats)
}

// PUT /api/v1/invoices/:id
func (c *InvoiceController) Update(ctx *gin.Context) {
	var req model.UpdateInvoiceRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	inv, err := c.svc.Update(ctx.Request.Context(), ctx.Param("id"), ctx.GetString("chamber_id"), &req)
	if err != nil {
		if errors.Is(err, service.ErrInvoiceNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "invoice not found"})
			return
		}
		c.logger.Error("update invoice", zap.Error(err))
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	ctx.JSON(http.StatusOK, inv)
}

// POST /api/v1/invoices/:id/pay
func (c *InvoiceController) RecordPayment(ctx *gin.Context) {
	var req model.RecordPaymentRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	pmt, err := c.svc.RecordPayment(
		ctx.Request.Context(),
		ctx.Param("id"),
		ctx.GetString("chamber_id"),
		ctx.GetString("user_id"),
		&req,
	)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvoiceNotFound):
			ctx.JSON(http.StatusNotFound, gin.H{"error": "invoice not found"})
		case errors.Is(err, service.ErrInvoiceCancelled):
			ctx.JSON(http.StatusUnprocessableEntity, gin.H{"error": "invoice is cancelled"})
		case errors.Is(err, service.ErrAlreadyPaid):
			ctx.JSON(http.StatusUnprocessableEntity, gin.H{"error": "invoice is already fully paid"})
		case errors.Is(err, service.ErrPaymentExceedsBalance):
			ctx.JSON(http.StatusUnprocessableEntity, gin.H{"error": "payment amount exceeds outstanding balance"})
		default:
			c.logger.Error("record payment", zap.Error(err))
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		}
		return
	}
	ctx.JSON(http.StatusCreated, pmt)
}

// DELETE /api/v1/invoices/:id
func (c *InvoiceController) Delete(ctx *gin.Context) {
	err := c.svc.Delete(ctx.Request.Context(), ctx.Param("id"), ctx.GetString("chamber_id"))
	if err != nil {
		if errors.Is(err, service.ErrInvoiceNotFound) {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "invoice not found"})
			return
		}
		c.logger.Error("delete invoice", zap.Error(err))
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "invoice deleted"})
}
