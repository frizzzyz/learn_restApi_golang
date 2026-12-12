package dto

import (
	"pos-api/internal/model"
)

type CreateUserRequest struct {
	Name     string `json:"name" binding:"required,min=2,max=80"`
	Email    string `json:"email" binding:"required,email,max=160"`
	Password string `json:"password" binding:"required,min=8,max=128"`
	Role     string `json:"role" binding:"required,oneof=owner admin cashier"`
}

type UserFilter struct {
	Search   string `form:"search" binding:"omitempty,max=80"`
	Role     string `form:"role" binding:"omitempty,oneof=owner admin cashier"`
	IsActive *bool  `form:"is_active"`
	PageQuery
}

type UpdateUserStatusRequest struct {
	IsActive *bool `json:"is_active" binding:"required"`
}

func NewUserResponse(u *model.User) UserResponse {
	role := ""
	if u.Role != nil {
		role = u.Role.Name
	}
	return UserResponse{
		ID:        u.ID,
		Name:      u.Name,
		Email:     u.Email,
		Role:      role,
		IsActive:  u.IsActive,
		CreatedAt: u.CreatedAt,
	}
}
