package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"pos-api/internal/dto"
	"pos-api/internal/middleware"
	"pos-api/internal/response"
	"pos-api/internal/service"
)

type Sale struct {
	service *service.SaleService
}

func NewSale(svc *service.SaleService) *Sale {
	return &Sale{service: svc}
}

func (h *Sale) Checkout(c *gin.Context) {
	var req dto.CheckoutRequest
	if !bindJSON(c, &req) {
		return
	}

	actor, ok := middleware.CurrentUser(c)
	if !ok {
		response.Fail(c, http.StatusUnauthorized, "token tidak ditemukan")
		return
	}

	result, err := h.service.Checkout(c.Request.Context(), actor.ID, actor.Name, req)
	if err != nil {
		abortWithError(c, err)
		return
	}
	response.OK(c, http.StatusCreated, "pembayaran diterima", result)
}

func (h *Sale) List(c *gin.Context) {
	var filter dto.SaleFilter
	if !bindQuery(c, &filter) {
		return
	}

	result, err := h.service.List(c.Request.Context(), filter)
	if err != nil {
		abortWithError(c, err)
		return
	}
	response.OK(c, http.StatusOK, "riwayat transaksi", result)
}

func (h *Sale) Get(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	result, err := h.service.Get(c.Request.Context(), id)
	if err != nil {
		abortWithError(c, err)
		return
	}
	response.OK(c, http.StatusOK, "detail transaksi", result)
}

func (h *Sale) Summary(c *gin.Context) {
	days := 7
	if raw := c.Query("days"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 || parsed > 30 {
			response.Fail(c, http.StatusBadRequest, "parameter tidak valid", response.FieldError{
				Field:   "days",
				Message: "days harus 1 sampai 30",
			})
			return
		}
		days = parsed
	}

	result, err := h.service.Summary(c.Request.Context(), days)
	if err != nil {
		abortWithError(c, err)
		return
	}
	response.OK(c, http.StatusOK, "ringkasan penjualan", result)
}
