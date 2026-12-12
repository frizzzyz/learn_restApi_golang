package model

import "time"

const (
	TableStatusAvailable   = "available"
	TableStatusBooked      = "booked"
	TableStatusMaintenance = "maintenance"
	TableStatusBilled      = "billed"
)

func IsTableStatus(status string) bool {
	switch status {
	case TableStatusAvailable, TableStatusBooked, TableStatusMaintenance, TableStatusBilled:
		return true
	default:
		return false
	}
}

type DiningTable struct {
	ID        uint64    `gorm:"primaryKey" json:"id"`
	Name      string    `json:"name"`
	Capacity  int       `json:"capacity"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (DiningTable) TableName() string {
	return "dining_tables"
}
