package repository

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"pos-api/internal/apperr"
	"pos-api/internal/model"
)

type ProductFilter struct {
	Search     string
	CategoryID *uint64
	IsActive   *bool
	Page       int
	Limit      int
}

type ProductRepository interface {
	Create(ctx context.Context, product *model.Product) error
	Update(ctx context.Context, product *model.Product) error
	FindByID(ctx context.Context, id uint64) (*model.Product, error)
	FindByIDs(ctx context.Context, ids []uint64) ([]model.Product, error)
	FindBySKU(ctx context.Context, sku string) (*model.Product, error)
	List(ctx context.Context, filter ProductFilter) ([]model.Product, int64, error)
	CountActive(ctx context.Context) (int64, error)
}

type productRepository struct {
	db *gorm.DB
}

func NewProductRepository(db *gorm.DB) ProductRepository {
	return &productRepository{db: db}
}

func (r *productRepository) Create(ctx context.Context, product *model.Product) error {
	err := r.db.WithContext(ctx).Create(product).Error
	return mapWriteError(err, "SKU sudah dipakai", "sku")
}

func (r *productRepository) Update(ctx context.Context, product *model.Product) error {
	result := r.db.WithContext(ctx).
		Model(product).
		Select("CategoryID", "Name", "SKU", "Price", "IsActive").
		Updates(product)
	if result.Error != nil {
		return mapWriteError(result.Error, "SKU sudah dipakai", "sku")
	}
	if result.RowsAffected == 0 {
		return apperr.NotFound("produk tidak ditemukan")
	}
	return nil
}

func (r *productRepository) FindByID(ctx context.Context, id uint64) (*model.Product, error) {
	var product model.Product
	err := r.db.WithContext(ctx).
		Preload("Category").
		First(&product, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.NotFound("produk tidak ditemukan")
	}
	if err != nil {
		return nil, err
	}
	return &product, nil
}

// FindByIDs mengambil semua produk yang diminta checkout dalam satu query,
// supaya harga dan status diambil dari database, bukan dari client.
func (r *productRepository) FindByIDs(ctx context.Context, ids []uint64) ([]model.Product, error) {
	products := make([]model.Product, 0, len(ids))
	err := r.db.WithContext(ctx).
		Where("id IN ?", ids).
		Find(&products).Error
	if err != nil {
		return nil, err
	}
	return products, nil
}

// FindBySKU dipakai untuk cek duplikat, jadi "tidak ada" bukan error.
func (r *productRepository) FindBySKU(ctx context.Context, sku string) (*model.Product, error) {
	var product model.Product
	err := r.db.WithContext(ctx).
		Where("upper(sku) = upper(?)", sku).
		First(&product).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &product, nil
}

func (r *productRepository) List(ctx context.Context, filter ProductFilter) ([]model.Product, int64, error) {
	query := r.db.WithContext(ctx).Model(&model.Product{})
	if filter.Search != "" {
		pattern := likePattern(filter.Search)
		query = query.Where("name ILIKE ? OR sku ILIKE ?", pattern, pattern)
	}
	if filter.CategoryID != nil {
		query = query.Where("category_id = ?", *filter.CategoryID)
	}
	if filter.IsActive != nil {
		query = query.Where("is_active = ?", *filter.IsActive)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	products := make([]model.Product, 0, filter.Limit)
	err := query.
		Preload("Category").
		Order("name ASC").
		Limit(filter.Limit).
		Offset((filter.Page - 1) * filter.Limit).
		Find(&products).Error
	if err != nil {
		return nil, 0, err
	}
	return products, total, nil
}

func (r *productRepository) CountActive(ctx context.Context) (int64, error) {
	var total int64
	err := r.db.WithContext(ctx).
		Model(&model.Product{}).
		Where("is_active = TRUE").
		Count(&total).Error
	return total, err
}
