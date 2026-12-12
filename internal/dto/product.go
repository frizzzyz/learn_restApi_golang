package dto

import (
	"time"

	"pos-api/internal/model"
)

type CreateProductRequest struct {
	CategoryID uint64 `json:"category_id" binding:"required"`
	Name       string `json:"name" binding:"required,min=2,max=120"`
	SKU        string `json:"sku" binding:"required,min=3,max=40"`
	Price      *Money `json:"price" binding:"required"`
	IsActive   *bool  `json:"is_active"`
}

type UpdateProductRequest struct {
	CategoryID uint64 `json:"category_id" binding:"required"`
	Name       string `json:"name" binding:"required,min=2,max=120"`
	SKU        string `json:"sku" binding:"required,min=3,max=40"`
	Price      *Money `json:"price" binding:"required"`
	IsActive   *bool  `json:"is_active"`
}

type ProductFilter struct {
	Search     string  `form:"search" binding:"omitempty,max=120"`
	CategoryID *uint64 `form:"category_id" binding:"omitempty,min=1"`
	IsActive   *bool   `form:"is_active"`
	PageQuery
}

type CategoryRef struct {
	ID   uint64 `json:"id"`
	Name string `json:"name"`
}

type ProductResponse struct {
	ID        uint64      `json:"id"`
	Category  CategoryRef `json:"category"`
	Name      string      `json:"name"`
	SKU       string      `json:"sku"`
	Price     Money       `json:"price"`
	IsActive  bool        `json:"is_active"`
	CreatedAt time.Time   `json:"created_at"`
	UpdatedAt time.Time   `json:"updated_at"`
}

func NewProductResponse(p *model.Product) ProductResponse {
	category := CategoryRef{ID: p.CategoryID}
	if p.Category != nil {
		category.Name = p.Category.Name
	}
	return ProductResponse{
		ID:        p.ID,
		Category:  category,
		Name:      p.Name,
		SKU:       p.SKU,
		Price:     NewMoney(p.Price),
		IsActive:  p.IsActive,
		CreatedAt: p.CreatedAt,
		UpdatedAt: p.UpdatedAt,
	}
}
