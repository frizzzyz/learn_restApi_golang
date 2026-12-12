package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"pos-api/internal/dto"
	"pos-api/internal/response"
	"pos-api/internal/service"
)

type Category struct {
	service *service.CategoryService
}

func NewCategory(svc *service.CategoryService) *Category {
	return &Category{service: svc}
}

func (h *Category) List(c *gin.Context) {
	var filter dto.CategoryFilter
	if !bindQuery(c, &filter) {
		return
	}

	result, err := h.service.List(c.Request.Context(), filter)
	if err != nil {
		abortWithError(c, err)
		return
	}
	response.OK(c, http.StatusOK, "daftar kategori", result)
}

func (h *Category) Get(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	result, err := h.service.Get(c.Request.Context(), id)
	if err != nil {
		abortWithError(c, err)
		return
	}
	response.OK(c, http.StatusOK, "detail kategori", result)
}

func (h *Category) Create(c *gin.Context) {
	var req dto.CreateCategoryRequest
	if !bindJSON(c, &req) {
		return
	}

	result, err := h.service.Create(c.Request.Context(), req)
	if err != nil {
		abortWithError(c, err)
		return
	}
	response.OK(c, http.StatusCreated, "kategori dibuat", result)
}

func (h *Category) Update(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	var req dto.UpdateCategoryRequest
	if !bindJSON(c, &req) {
		return
	}

	result, err := h.service.Update(c.Request.Context(), id, req)
	if err != nil {
		abortWithError(c, err)
		return
	}
	response.OK(c, http.StatusOK, "kategori diperbarui", result)
}

func (h *Category) Delete(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	if err := h.service.Delete(c.Request.Context(), id); err != nil {
		abortWithError(c, err)
		return
	}
	response.OK(c, http.StatusOK, "kategori dihapus", nil)
}
