package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"pos-api/internal/dto"
	"pos-api/internal/response"
	"pos-api/internal/service"
)

type Product struct {
	service *service.ProductService
}

func NewProduct(svc *service.ProductService) *Product {
	return &Product{service: svc}
}

func (h *Product) List(c *gin.Context) {
	var filter dto.ProductFilter
	if !bindQuery(c, &filter) {
		return
	}

	result, err := h.service.List(c.Request.Context(), filter)
	if err != nil {
		abortWithError(c, err)
		return
	}
	response.OK(c, http.StatusOK, "daftar produk", result)
}

func (h *Product) Get(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	result, err := h.service.Get(c.Request.Context(), id)
	if err != nil {
		abortWithError(c, err)
		return
	}
	response.OK(c, http.StatusOK, "detail produk", result)
}

func (h *Product) Create(c *gin.Context) {
	var req dto.CreateProductRequest
	if !bindJSON(c, &req) {
		return
	}

	result, err := h.service.Create(c.Request.Context(), req)
	if err != nil {
		abortWithError(c, err)
		return
	}
	response.OK(c, http.StatusCreated, "produk dibuat", result)
}

func (h *Product) Update(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	var req dto.UpdateProductRequest
	if !bindJSON(c, &req) {
		return
	}

	result, err := h.service.Update(c.Request.Context(), id, req)
	if err != nil {
		abortWithError(c, err)
		return
	}
	response.OK(c, http.StatusOK, "produk diperbarui", result)
}

func (h *Product) Delete(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	if err := h.service.Delete(c.Request.Context(), id); err != nil {
		abortWithError(c, err)
		return
	}
	response.OK(c, http.StatusOK, "produk dinonaktifkan", nil)
}
