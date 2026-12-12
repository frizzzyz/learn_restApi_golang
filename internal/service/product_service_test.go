package service_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/shopspring/decimal"

	"pos-api/internal/apperr"
	"pos-api/internal/dto"
	"pos-api/internal/model"
	"pos-api/internal/repository"
	"pos-api/internal/service"
)

type fakeProductRepo struct {
	create      func(*model.Product) error
	update      func(*model.Product) error
	findByID    func(uint64) (*model.Product, error)
	findByIDs   func([]uint64) ([]model.Product, error)
	findBySKU   func(string) (*model.Product, error)
	list        func(repository.ProductFilter) ([]model.Product, int64, error)
	countActive func() (int64, error)
}

func (f *fakeProductRepo) Create(_ context.Context, p *model.Product) error {
	if f.create == nil {
		return nil
	}
	return f.create(p)
}

func (f *fakeProductRepo) Update(_ context.Context, p *model.Product) error {
	if f.update == nil {
		return nil
	}
	return f.update(p)
}

func (f *fakeProductRepo) FindByID(_ context.Context, id uint64) (*model.Product, error) {
	if f.findByID == nil {
		return nil, apperr.NotFound("produk tidak ditemukan")
	}
	return f.findByID(id)
}

func (f *fakeProductRepo) FindBySKU(_ context.Context, sku string) (*model.Product, error) {
	if f.findBySKU == nil {
		return nil, nil
	}
	return f.findBySKU(sku)
}

func (f *fakeProductRepo) FindByIDs(_ context.Context, ids []uint64) ([]model.Product, error) {
	if f.findByIDs == nil {
		return nil, nil
	}
	return f.findByIDs(ids)
}

func (f *fakeProductRepo) CountActive(_ context.Context) (int64, error) {
	if f.countActive == nil {
		return 0, nil
	}
	return f.countActive()
}

func (f *fakeProductRepo) List(_ context.Context, filter repository.ProductFilter) ([]model.Product, int64, error) {
	if f.list == nil {
		return nil, 0, nil
	}
	return f.list(filter)
}

func activeCategory(id uint64) *fakeCategoryRepo {
	return &fakeCategoryRepo{findByID: func(categoryID uint64) (*model.Category, error) {
		return &model.Category{ID: categoryID, Name: "Kopi"}, nil
	}}
}

func moneyPtr(t *testing.T, raw string) *dto.Money {
	t.Helper()
	var m dto.Money
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		t.Fatalf("gagal menyiapkan money: %v", err)
	}
	return &m
}

func TestProductCreateNormalizesInput(t *testing.T) {
	var saved *model.Product
	repo := &fakeProductRepo{create: func(p *model.Product) error {
		saved = p
		return nil
	}}
	svc := service.NewProductService(repo, activeCategory(3))

	result, err := svc.Create(context.Background(), dto.CreateProductRequest{
		CategoryID: 3,
		Name:       "  Cafe Latte ",
		SKU:        " kop-002 ",
		Price:      moneyPtr(t, "25000.555"),
	})
	if err != nil {
		t.Fatalf("tidak boleh error: %v", err)
	}
	if saved.SKU != "KOP-002" {
		t.Fatalf("SKU harus huruf besar, dapat %q", saved.SKU)
	}
	if saved.Name != "Cafe Latte" {
		t.Fatalf("nama harus dirapikan, dapat %q", saved.Name)
	}
	if !saved.Price.Equal(decimal.RequireFromString("25000.56")) {
		t.Fatalf("harga harus dibulatkan 2 desimal, dapat %s", saved.Price)
	}
	if !saved.IsActive {
		t.Fatal("produk baru harus aktif kalau is_active tidak dikirim")
	}
	if result.Category.Name != "Kopi" {
		t.Fatalf("nama kategori harus ikut di response, dapat %q", result.Category.Name)
	}
}

func TestProductCreateRejectsBadPrice(t *testing.T) {
	cases := []struct {
		name  string
		price string
	}{
		{name: "bukan angka", price: `"abc"`},
		{name: "negatif", price: "-1"},
		{name: "terlalu besar", price: "10000000000"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc := service.NewProductService(&fakeProductRepo{}, activeCategory(1))
			_, err := svc.Create(context.Background(), dto.CreateProductRequest{
				CategoryID: 1,
				Name:       "Uji",
				SKU:        "UJI-1",
				Price:      moneyPtr(t, tc.price),
			})
			assertFieldError(t, err, apperr.KindValidation, "price")
		})
	}
}

func TestProductCreateRequiresPrice(t *testing.T) {
	svc := service.NewProductService(&fakeProductRepo{}, activeCategory(1))
	_, err := svc.Create(context.Background(), dto.CreateProductRequest{
		CategoryID: 1,
		Name:       "Uji",
		SKU:        "UJI-1",
	})
	assertFieldError(t, err, apperr.KindValidation, "price")
}

func TestProductCreateRejectsDuplicateSKU(t *testing.T) {
	repo := &fakeProductRepo{
		findBySKU: func(string) (*model.Product, error) {
			return &model.Product{ID: 9, SKU: "KOP-001"}, nil
		},
		create: func(*model.Product) error {
			t.Fatal("create tidak boleh dipanggil saat SKU duplikat")
			return nil
		},
	}
	svc := service.NewProductService(repo, activeCategory(1))

	_, err := svc.Create(context.Background(), dto.CreateProductRequest{
		CategoryID: 1,
		Name:       "Uji",
		SKU:        "kop-001",
		Price:      moneyPtr(t, "1000"),
	})
	assertFieldError(t, err, apperr.KindConflict, "sku")
}

func TestProductCreateRejectsMissingCategory(t *testing.T) {
	missing := &fakeCategoryRepo{findByID: func(uint64) (*model.Category, error) {
		return nil, apperr.NotFound("kategori tidak ditemukan")
	}}
	svc := service.NewProductService(&fakeProductRepo{}, missing)

	_, err := svc.Create(context.Background(), dto.CreateProductRequest{
		CategoryID: 999,
		Name:       "Uji",
		SKU:        "UJI-1",
		Price:      moneyPtr(t, "1000"),
	})
	assertFieldError(t, err, apperr.KindValidation, "category_id")
}

func TestProductUpdateChangesFields(t *testing.T) {
	existing := &model.Product{ID: 4, CategoryID: 1, Name: "Lama", SKU: "OLD-1", IsActive: true}
	var saved *model.Product
	repo := &fakeProductRepo{
		findByID: func(uint64) (*model.Product, error) { return existing, nil },
		update: func(p *model.Product) error {
			saved = p
			return nil
		},
	}
	svc := service.NewProductService(repo, activeCategory(1))

	_, err := svc.Update(context.Background(), 4, dto.UpdateProductRequest{
		CategoryID: 1,
		Name:       "Baru",
		SKU:        "NEW-1",
		Price:      moneyPtr(t, "9000"),
	})
	if err != nil {
		t.Fatalf("tidak boleh error: %v", err)
	}
	if saved.Name != "Baru" || saved.SKU != "NEW-1" {
		t.Fatalf("perubahan produk tidak tersimpan: %+v", saved)
	}
}

func TestProductDeleteDeactivates(t *testing.T) {
	existing := &model.Product{ID: 5, Name: "Lama", IsActive: true}
	var saved *model.Product
	repo := &fakeProductRepo{
		findByID: func(uint64) (*model.Product, error) { return existing, nil },
		update: func(p *model.Product) error {
			saved = p
			return nil
		},
	}
	svc := service.NewProductService(repo, activeCategory(1))

	if err := svc.Delete(context.Background(), 5); err != nil {
		t.Fatalf("tidak boleh error: %v", err)
	}
	if saved == nil || saved.IsActive {
		t.Fatal("produk harus dinonaktifkan, bukan dihapus")
	}
}
