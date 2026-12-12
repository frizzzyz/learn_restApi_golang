package repository

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"pos-api/internal/apperr"
	"pos-api/internal/model"
)

type CategoryFilter struct {
	Search string
	Page   int
	Limit  int
}

type CategoryRepository interface {
	Create(ctx context.Context, category *model.Category) error
	Update(ctx context.Context, category *model.Category) error
	Delete(ctx context.Context, id uint64) error
	FindByID(ctx context.Context, id uint64) (*model.Category, error)
	FindByName(ctx context.Context, name string) (*model.Category, error)
	List(ctx context.Context, filter CategoryFilter) ([]model.Category, int64, error)
	CountProducts(ctx context.Context, categoryID uint64) (int64, error)
}

type categoryRepository struct {
	db *gorm.DB
}

func NewCategoryRepository(db *gorm.DB) CategoryRepository {
	return &categoryRepository{db: db}
}

func (r *categoryRepository) Create(ctx context.Context, category *model.Category) error {
	err := r.db.WithContext(ctx).Create(category).Error
	return mapWriteError(err, "nama kategori sudah dipakai", "name")
}

func (r *categoryRepository) Update(ctx context.Context, category *model.Category) error {
	result := r.db.WithContext(ctx).
		Model(category).
		Select("Name", "Description").
		Updates(category)
	if result.Error != nil {
		return mapWriteError(result.Error, "nama kategori sudah dipakai", "name")
	}
	if result.RowsAffected == 0 {
		return apperr.NotFound("kategori tidak ditemukan")
	}
	return nil
}

func (r *categoryRepository) Delete(ctx context.Context, id uint64) error {
	result := r.db.WithContext(ctx).Delete(&model.Category{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return apperr.NotFound("kategori tidak ditemukan")
	}
	return nil
}

func (r *categoryRepository) FindByID(ctx context.Context, id uint64) (*model.Category, error) {
	var category model.Category
	err := r.db.WithContext(ctx).First(&category, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.NotFound("kategori tidak ditemukan")
	}
	if err != nil {
		return nil, err
	}
	return &category, nil
}

// FindByName dipakai untuk cek duplikat, jadi "tidak ada" bukan error.
func (r *categoryRepository) FindByName(ctx context.Context, name string) (*model.Category, error) {
	var category model.Category
	err := r.db.WithContext(ctx).
		Where("lower(name) = lower(?)", name).
		First(&category).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &category, nil
}

func (r *categoryRepository) List(ctx context.Context, filter CategoryFilter) ([]model.Category, int64, error) {
	query := r.db.WithContext(ctx).Model(&model.Category{})
	if filter.Search != "" {
		query = query.Where("name ILIKE ?", likePattern(filter.Search))
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	categories := make([]model.Category, 0, filter.Limit)
	err := query.
		Order("name ASC").
		Limit(filter.Limit).
		Offset((filter.Page - 1) * filter.Limit).
		Find(&categories).Error
	if err != nil {
		return nil, 0, err
	}
	return categories, total, nil
}

func (r *categoryRepository) CountProducts(ctx context.Context, categoryID uint64) (int64, error) {
	var total int64
	err := r.db.WithContext(ctx).
		Model(&model.Product{}).
		Where("category_id = ?", categoryID).
		Count(&total).Error
	return total, err
}
