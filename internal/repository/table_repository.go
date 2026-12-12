package repository

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"pos-api/internal/apperr"
	"pos-api/internal/model"
)

type TableRepository interface {
	Create(ctx context.Context, table *model.DiningTable) error
	List(ctx context.Context) ([]model.DiningTable, error)
	FindByID(ctx context.Context, id uint64) (*model.DiningTable, error)
	UpdateStatus(ctx context.Context, id uint64, status string) (*model.DiningTable, error)
}

type tableRepository struct {
	db *gorm.DB
}

func NewTableRepository(db *gorm.DB) TableRepository {
	return &tableRepository{db: db}
}

func (r *tableRepository) Create(ctx context.Context, table *model.DiningTable) error {
	return r.db.WithContext(ctx).Create(table).Error
}

func (r *tableRepository) List(ctx context.Context) ([]model.DiningTable, error) {
	tables := make([]model.DiningTable, 0, 16)
	err := r.db.WithContext(ctx).Order("name ASC").Find(&tables).Error
	if err != nil {
		return nil, err
	}
	return tables, nil
}

func (r *tableRepository) FindByID(ctx context.Context, id uint64) (*model.DiningTable, error) {
	var table model.DiningTable
	err := r.db.WithContext(ctx).First(&table, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.NotFound("meja tidak ditemukan")
	}
	if err != nil {
		return nil, err
	}
	return &table, nil
}

func (r *tableRepository) UpdateStatus(ctx context.Context, id uint64, status string) (*model.DiningTable, error) {
	result := r.db.WithContext(ctx).
		Model(&model.DiningTable{}).
		Where("id = ?", id).
		Updates(map[string]any{"status": status, "updated_at": time.Now()})
	if result.Error != nil {
		return nil, result.Error
	}
	if result.RowsAffected == 0 {
		return nil, apperr.NotFound("meja tidak ditemukan")
	}
	return r.FindByID(ctx, id)
}
