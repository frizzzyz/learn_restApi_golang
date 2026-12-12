package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"pos-api/internal/dto"
	"pos-api/internal/response"
	"pos-api/internal/service"
)

type Table struct {
	service *service.TableService
}

func NewTable(svc *service.TableService) *Table {
	return &Table{service: svc}
}

func (h *Table) List(c *gin.Context) {
	result, err := h.service.List(c.Request.Context())
	if err != nil {
		abortWithError(c, err)
		return
	}
	response.OK(c, http.StatusOK, "daftar meja", result)
}

func (h *Table) SetStatus(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	var req dto.UpdateTableStatusRequest
	if !bindJSON(c, &req) {
		return
	}

	result, err := h.service.SetStatus(c.Request.Context(), id, req)
	if err != nil {
		abortWithError(c, err)
		return
	}
	response.OK(c, http.StatusOK, "status meja diperbarui", result)
}
