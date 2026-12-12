package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"pos-api/internal/dto"
	"pos-api/internal/response"
	"pos-api/internal/service"
)

type Auth struct {
	service *service.AuthService
}

func NewAuth(svc *service.AuthService) *Auth {
	return &Auth{service: svc}
}

func (h *Auth) Login(c *gin.Context) {
	var req dto.LoginRequest
	if !bindJSON(c, &req) {
		return
	}

	result, err := h.service.Login(c.Request.Context(), req)
	if err != nil {
		abortWithError(c, err)
		return
	}
	response.OK(c, http.StatusOK, "login berhasil", result)
}
