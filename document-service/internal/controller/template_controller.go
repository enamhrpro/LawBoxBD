package controller

import (
	"net/http"

	"document-service/internal/tmpl"

	"github.com/gin-gonic/gin"
)

type TemplateController struct{}

func NewTemplateController() *TemplateController {
	return &TemplateController{}
}

func (c *TemplateController) List(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, tmpl.AllTemplates())
}

func (c *TemplateController) GetByName(ctx *gin.Context) {
	name := ctx.Param("name")
	info, ok := tmpl.GetInfo(name)
	if !ok {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "template not found"})
		return
	}
	ctx.JSON(http.StatusOK, info)
}
