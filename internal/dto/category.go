package dto

import (
	"time"

	"pos-api/internal/model"
)

type CreateCategoryRequest struct {
	Name        string `json:"name" binding:"required,min=2,max=80"`
	Description string `json:"description" binding:"max=500"`
}

type UpdateCategoryRequest struct {
	Name        string `json:"name" binding:"required,min=2,max=80"`
	Description string `json:"description" binding:"max=500"`
}

type CategoryResponse struct {
	ID          uint64    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func NewCategoryResponse(c *model.Category) CategoryResponse {
	description := ""
	if c.Description != nil {
		description = *c.Description
	}
	return CategoryResponse{
		ID:          c.ID,
		Name:        c.Name,
		Description: description,
		CreatedAt:   c.CreatedAt,
		UpdatedAt:   c.UpdatedAt,
	}
}

type CategoryFilter struct {
	Search string `form:"search" binding:"omitempty,max=80"`
	PageQuery
}
