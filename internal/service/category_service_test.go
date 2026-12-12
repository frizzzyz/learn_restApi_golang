package service_test

import (
	"context"
	"errors"
	"testing"

	"pos-api/internal/apperr"
	"pos-api/internal/dto"
	"pos-api/internal/model"
	"pos-api/internal/repository"
	"pos-api/internal/service"
)

type fakeCategoryRepo struct {
	create        func(*model.Category) error
	update        func(*model.Category) error
	delete        func(uint64) error
	findByID      func(uint64) (*model.Category, error)
	findByName    func(string) (*model.Category, error)
	list          func(repository.CategoryFilter) ([]model.Category, int64, error)
	countProducts func(uint64) (int64, error)
}

func (f *fakeCategoryRepo) Create(_ context.Context, c *model.Category) error {
	if f.create == nil {
		return nil
	}
	return f.create(c)
}

func (f *fakeCategoryRepo) Update(_ context.Context, c *model.Category) error {
	if f.update == nil {
		return nil
	}
	return f.update(c)
}

func (f *fakeCategoryRepo) Delete(_ context.Context, id uint64) error {
	if f.delete == nil {
		return nil
	}
	return f.delete(id)
}

func (f *fakeCategoryRepo) FindByID(_ context.Context, id uint64) (*model.Category, error) {
	if f.findByID == nil {
		return nil, apperr.NotFound("kategori tidak ditemukan")
	}
	return f.findByID(id)
}

func (f *fakeCategoryRepo) FindByName(_ context.Context, name string) (*model.Category, error) {
	if f.findByName == nil {
		return nil, nil
	}
	return f.findByName(name)
}

func (f *fakeCategoryRepo) List(_ context.Context, filter repository.CategoryFilter) ([]model.Category, int64, error) {
	if f.list == nil {
		return nil, 0, nil
	}
	return f.list(filter)
}

func (f *fakeCategoryRepo) CountProducts(_ context.Context, id uint64) (int64, error) {
	if f.countProducts == nil {
		return 0, nil
	}
	return f.countProducts(id)
}

func TestCategoryCreateTrimsAndStoresEmptyDescriptionAsNull(t *testing.T) {
	var saved *model.Category
	repo := &fakeCategoryRepo{create: func(c *model.Category) error {
		saved = c
		c.ID = 7
		return nil
	}}
	svc := service.NewCategoryService(repo)

	result, err := svc.Create(context.Background(), dto.CreateCategoryRequest{
		Name:        "  Kopi  ",
		Description: "   ",
	})
	if err != nil {
		t.Fatalf("tidak boleh error: %v", err)
	}
	if saved.Name != "Kopi" {
		t.Fatalf("nama harus dirapikan, dapat %q", saved.Name)
	}
	if saved.Description != nil {
		t.Fatalf("deskripsi kosong harus null, dapat %q", *saved.Description)
	}
	if result.ID != 7 {
		t.Fatalf("id response harus 7, dapat %d", result.ID)
	}
}

func TestCategoryCreateRejectsDuplicateName(t *testing.T) {
	repo := &fakeCategoryRepo{
		findByName: func(string) (*model.Category, error) {
			return &model.Category{ID: 1, Name: "Kopi"}, nil
		},
		create: func(*model.Category) error {
			t.Fatal("create tidak boleh dipanggil saat duplikat")
			return nil
		},
	}
	svc := service.NewCategoryService(repo)

	_, err := svc.Create(context.Background(), dto.CreateCategoryRequest{Name: "kopi"})
	assertFieldError(t, err, apperr.KindConflict, "name")
}

func TestCategoryCreateRejectsShortName(t *testing.T) {
	svc := service.NewCategoryService(&fakeCategoryRepo{})

	_, err := svc.Create(context.Background(), dto.CreateCategoryRequest{Name: " K "})
	assertFieldError(t, err, apperr.KindValidation, "name")
}

func TestCategoryUpdateAllowsOwnName(t *testing.T) {
	repo := &fakeCategoryRepo{
		findByID: func(id uint64) (*model.Category, error) {
			return &model.Category{ID: id, Name: "Kopi"}, nil
		},
		findByName: func(string) (*model.Category, error) {
			return &model.Category{ID: 3, Name: "Kopi"}, nil
		},
	}
	svc := service.NewCategoryService(repo)

	result, err := svc.Update(context.Background(), 3, dto.UpdateCategoryRequest{Name: "Kopi"})
	if err != nil {
		t.Fatalf("nama sendiri tidak boleh dianggap duplikat: %v", err)
	}
	if result.Name != "Kopi" {
		t.Fatalf("nama tidak sesuai: %q", result.Name)
	}
}

func TestCategoryDeleteBlockedWhenProductsExist(t *testing.T) {
	repo := &fakeCategoryRepo{
		findByID: func(id uint64) (*model.Category, error) {
			return &model.Category{ID: id, Name: "Kopi"}, nil
		},
		countProducts: func(uint64) (int64, error) { return 2, nil },
		delete: func(uint64) error {
			t.Fatal("delete tidak boleh dipanggil kalau masih dipakai")
			return nil
		},
	}
	svc := service.NewCategoryService(repo)

	err := svc.Delete(context.Background(), 1)
	assertFieldError(t, err, apperr.KindConflict, "category_id")
}

func TestCategoryListNormalizesPagination(t *testing.T) {
	var got repository.CategoryFilter
	repo := &fakeCategoryRepo{list: func(filter repository.CategoryFilter) ([]model.Category, int64, error) {
		got = filter
		return []model.Category{}, 0, nil
	}}
	svc := service.NewCategoryService(repo)

	_, err := svc.List(context.Background(), dto.CategoryFilter{})
	if err != nil {
		t.Fatalf("tidak boleh error: %v", err)
	}
	if got.Page != 1 || got.Limit != 20 {
		t.Fatalf("pagination default salah: page=%d limit=%d", got.Page, got.Limit)
	}
}

func assertFieldError(t *testing.T, err error, kind apperr.Kind, field string) {
	t.Helper()

	var appErr *apperr.Error
	if !errors.As(err, &appErr) {
		t.Fatalf("harus mengembalikan apperr, dapat %v", err)
	}
	if appErr.Kind != kind {
		t.Fatalf("kind salah: dapat %d, mau %d", appErr.Kind, kind)
	}
	for _, f := range appErr.Fields {
		if f.Field == field {
			return
		}
	}
	t.Fatalf("field error %q tidak ada di %+v", field, appErr.Fields)
}
