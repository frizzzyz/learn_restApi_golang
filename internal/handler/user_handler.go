package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"pos-api/internal/dto"
	"pos-api/internal/middleware"
	"pos-api/internal/response"
	"pos-api/internal/service"
)

type User struct {
	service *service.UserService
}

func NewUser(svc *service.UserService) *User {
	return &User{service: svc}
}

func (h *User) List(c *gin.Context) {
	var filter dto.UserFilter
	if !bindQuery(c, &filter) {
		return
	}

	result, err := h.service.List(c.Request.Context(), filter)
	if err != nil {
		abortWithError(c, err)
		return
	}
	response.OK(c, http.StatusOK, "daftar pengguna", result)
}

func (h *User) Create(c *gin.Context) {
	var req dto.CreateUserRequest
	if !bindJSON(c, &req) {
		return
	}

	result, err := h.service.Create(c.Request.Context(), req)
	if err != nil {
		abortWithError(c, err)
		return
	}
	response.OK(c, http.StatusCreated, "pengguna dibuat", result)
}

func (h *User) SetStatus(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	var req dto.UpdateUserStatusRequest
	if !bindJSON(c, &req) {
		return
	}

	actor, ok := middleware.CurrentUser(c)
	if !ok {
		response.Fail(c, http.StatusUnauthorized, "token tidak ditemukan")
		return
	}

	result, err := h.service.SetActive(c.Request.Context(), actor.ID, id, *req.IsActive)
	if err != nil {
		abortWithError(c, err)
		return
	}

	message := "pengguna diaktifkan"
	if !result.IsActive {
		message = "pengguna dinonaktifkan"
	}
	response.OK(c, http.StatusOK, message, result)
}
