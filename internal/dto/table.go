package dto

import (
	"time"

	"pos-api/internal/model"
)

type TableResponse struct {
	ID        uint64    `json:"id"`
	Name      string    `json:"name"`
	Capacity  int       `json:"capacity"`
	Status    string    `json:"status"`
	UpdatedAt time.Time `json:"updated_at"`
}

type UpdateTableStatusRequest struct {
	Status string `json:"status" binding:"required,oneof=available booked maintenance billed"`
}

func NewTableResponse(table *model.DiningTable) TableResponse {
	return TableResponse{
		ID:        table.ID,
		Name:      table.Name,
		Capacity:  table.Capacity,
		Status:    table.Status,
		UpdatedAt: table.UpdatedAt,
	}
}
