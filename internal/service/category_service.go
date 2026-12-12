package service

import (
	"context"
	"strings"
	"unicode/utf8"

	"pos-api/internal/apperr"
	"pos-api/internal/dto"
	"pos-api/internal/model"
	"pos-api/internal/repository"
)

type CategoryService struct {
	categories repository.CategoryRepository
}

func NewCategoryService(categories repository.CategoryRepository) *CategoryService {
	return &CategoryService{categories: categories}
}

func (s *CategoryService) Create(ctx context.Context, req dto.CreateCategoryRequest) (dto.CategoryResponse, error) {
	name, description, err := validateCategoryInput(req.Name, req.Description)
	if err != nil {
		return dto.CategoryResponse{}, err
	}

	existing, err := s.categories.FindByName(ctx, name)
	if err != nil {
		return dto.CategoryResponse{}, err
	}
	if existing != nil {
		return dto.CategoryResponse{}, nameConflict(name)
	}

	category := &model.Category{Name: name, Description: description}
	if err := s.categories.Create(ctx, category); err != nil {
		return dto.CategoryResponse{}, err
	}
	return dto.NewCategoryResponse(category), nil
}

func (s *CategoryService) Update(ctx context.Context, id uint64, req dto.UpdateCategoryRequest) (dto.CategoryResponse, error) {
	name, description, err := validateCategoryInput(req.Name, req.Description)
	if err != nil {
		return dto.CategoryResponse{}, err
	}

	category, err := s.categories.FindByID(ctx, id)
	if err != nil {
		return dto.CategoryResponse{}, err
	}

	existing, err := s.categories.FindByName(ctx, name)
	if err != nil {
		return dto.CategoryResponse{}, err
	}
	if existing != nil && existing.ID != id {
		return dto.CategoryResponse{}, nameConflict(name)
	}

	category.Name = name
	category.Description = description
	if err := s.categories.Update(ctx, category); err != nil {
		return dto.CategoryResponse{}, err
	}
	return dto.NewCategoryResponse(category), nil
}

func (s *CategoryService) Delete(ctx context.Context, id uint64) error {
	category, err := s.categories.FindByID(ctx, id)
	if err != nil {
		return err
	}

	used, err := s.categories.CountProducts(ctx, category.ID)
	if err != nil {
		return err
	}
	if used > 0 {
		return apperr.Conflict(
			"kategori masih dipakai produk, jadi belum bisa dihapus",
			apperr.Field{Field: "category_id", Message: "kategori masih dipakai produk"},
		)
	}

	return s.categories.Delete(ctx, id)
}

func (s *CategoryService) Get(ctx context.Context, id uint64) (dto.CategoryResponse, error) {
	category, err := s.categories.FindByID(ctx, id)
	if err != nil {
		return dto.CategoryResponse{}, err
	}
	return dto.NewCategoryResponse(category), nil
}

func (s *CategoryService) List(ctx context.Context, filter dto.CategoryFilter) (dto.Page[dto.CategoryResponse], error) {
	filter.Normalize()

	categories, total, err := s.categories.List(ctx, repository.CategoryFilter{
		Search: strings.TrimSpace(filter.Search),
		Page:   filter.Page,
		Limit:  filter.Limit,
	})
	if err != nil {
		return dto.Page[dto.CategoryResponse]{}, err
	}

	items := make([]dto.CategoryResponse, 0, len(categories))
	for i := range categories {
		items = append(items, dto.NewCategoryResponse(&categories[i]))
	}

	return dto.Page[dto.CategoryResponse]{
		Items: items,
		Meta:  dto.NewPageMeta(filter.PageQuery, total),
	}, nil
}

func validateCategoryInput(rawName, rawDescription string) (string, *string, error) {
	name := strings.TrimSpace(rawName)
	if utf8.RuneCountInString(name) < 2 {
		return "", nil, apperr.Validation(
			"validasi gagal",
			apperr.Field{Field: "name", Message: "nama kategori minimal 2 karakter"},
		)
	}

	description := strings.TrimSpace(rawDescription)
	if utf8.RuneCountInString(description) > 500 {
		return "", nil, apperr.Validation(
			"validasi gagal",
			apperr.Field{Field: "description", Message: "deskripsi maksimal 500 karakter"},
		)
	}

	var descriptionPtr *string
	if description != "" {
		descriptionPtr = &description
	}
	return name, descriptionPtr, nil
}

func nameConflict(name string) error {
	return apperr.Conflict(
		"nama kategori sudah dipakai",
		apperr.Field{Field: "name", Message: "nama kategori sudah dipakai: " + name},
	)
}
