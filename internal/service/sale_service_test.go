package service_test

import (
	"context"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"pos-api/internal/apperr"
	"pos-api/internal/dto"
	"pos-api/internal/model"
	"pos-api/internal/repository"
	"pos-api/internal/service"
)

type fakeSaleRepo struct {
	nextSeq   func() (int64, error)
	create    func(*model.Sale, *model.AuditLog) error
	findByID  func(uint64) (*model.Sale, error)
	list      func(repository.SaleFilter) ([]model.Sale, int64, error)
	listSince func(time.Time) ([]model.Sale, error)
	popular   func(time.Time, int) ([]repository.PopularRow, error)
	logs      func(uint64) ([]model.AuditLog, error)
}

func (f *fakeSaleRepo) NextInvoiceSequence(context.Context) (int64, error) {
	if f.nextSeq == nil {
		return 1, nil
	}
	return f.nextSeq()
}

func (f *fakeSaleRepo) Create(_ context.Context, sale *model.Sale, log *model.AuditLog) error {
	if f.create == nil {
		sale.ID = 1
		return nil
	}
	return f.create(sale, log)
}

func (f *fakeSaleRepo) FindByID(_ context.Context, id uint64) (*model.Sale, error) {
	if f.findByID == nil {
		return nil, apperr.NotFound("transaksi tidak ditemukan")
	}
	return f.findByID(id)
}

func (f *fakeSaleRepo) List(_ context.Context, filter repository.SaleFilter) ([]model.Sale, int64, error) {
	if f.list == nil {
		return nil, 0, nil
	}
	return f.list(filter)
}

func (f *fakeSaleRepo) ListSince(_ context.Context, since time.Time) ([]model.Sale, error) {
	if f.listSince == nil {
		return nil, nil
	}
	return f.listSince(since)
}

func (f *fakeSaleRepo) PopularSince(_ context.Context, since time.Time, limit int) ([]repository.PopularRow, error) {
	if f.popular == nil {
		return nil, nil
	}
	return f.popular(since, limit)
}

func (f *fakeSaleRepo) LogsForSale(_ context.Context, saleID uint64) ([]model.AuditLog, error) {
	if f.logs == nil {
		return nil, nil
	}
	return f.logs(saleID)
}

func catalogProducts() *fakeProductRepo {
	return &fakeProductRepo{findByIDs: func(ids []uint64) ([]model.Product, error) {
		products := make([]model.Product, 0, len(ids))
		for _, id := range ids {
			switch id {
			case 1:
				products = append(products, model.Product{
					ID: 1, Name: "Cafe Latte", SKU: "KOP-002",
					Price: decimal.RequireFromString("25000.00"), IsActive: true,
				})
			case 2:
				products = append(products, model.Product{
					ID: 2, Name: "Croissant Butter", SKU: "MKN-001",
					Price: decimal.RequireFromString("22000.00"), IsActive: true,
				})
			case 3:
				products = append(products, model.Product{
					ID: 3, Name: "Produk Lama", SKU: "OLD-001",
					Price: decimal.RequireFromString("10000.00"), IsActive: false,
				})
			}
		}
		return products, nil
	}}
}

func TestCheckoutComputesTotalAndChange(t *testing.T) {
	var savedSale *model.Sale
	var savedLog *model.AuditLog
	repo := &fakeSaleRepo{
		nextSeq: func() (int64, error) { return 42, nil },
		create: func(sale *model.Sale, log *model.AuditLog) error {
			sale.ID = 9
			for i := range sale.Items {
				sale.Items[i].ID = uint64(i + 1)
			}
			sale.Payment.ID = 1
			savedSale = sale
			savedLog = log
			return nil
		},
	}
	svc := service.NewSaleService(repo, catalogProducts())

	result, err := svc.Checkout(context.Background(), 4, "Sari", dto.CheckoutRequest{
		TableLabel: "07",
		PaidAmount: moneyPtr(t, "100000"),
		Items: []dto.CheckoutItem{
			{ProductID: 1, Quantity: 2, Note: "less sugar"},
			{ProductID: 2, Quantity: 1},
		},
	})
	if err != nil {
		t.Fatalf("checkout seharusnya berhasil: %v", err)
	}

	if savedSale == nil || savedLog == nil {
		t.Fatal("penjualan dan log harus disimpan")
	}
	if !savedSale.Total.Equal(decimal.RequireFromString("72000")) {
		t.Fatalf("total salah: %s", savedSale.Total)
	}
	if !savedSale.Payment.ChangeAmount.Equal(decimal.RequireFromString("28000")) {
		t.Fatalf("kembalian salah: %s", savedSale.Payment.ChangeAmount)
	}
	if savedSale.Payment.PaymentMethod != model.PaymentMethodCash {
		t.Fatalf("metode pembayaran salah: %q", savedSale.Payment.PaymentMethod)
	}
	if savedSale.Items[0].ProductName != "Cafe Latte" || savedSale.Items[0].ProductSKU != "KOP-002" {
		t.Fatal("snapshot produk tidak tersimpan")
	}
	if !savedSale.Items[0].Subtotal.Equal(decimal.RequireFromString("50000")) {
		t.Fatalf("subtotal item salah: %s", savedSale.Items[0].Subtotal)
	}
	if savedSale.Items[0].Note == nil || *savedSale.Items[0].Note != "less sugar" {
		t.Fatal("catatan item tidak tersimpan")
	}
	if savedLog.Action != "sale.created" || savedLog.Entity != "sale" {
		t.Fatalf("log transaksi tidak sesuai: %+v", savedLog)
	}
	if savedSale.InvoiceNumber == "" {
		t.Fatal("nomor invoice harus diisi")
	}
	if len(result.Items) != 2 || result.ItemCount != 3 {
		t.Fatalf("response item salah: %+v", result)
	}
	if result.Cashier.Name != "Sari" {
		t.Fatalf("nama kasir salah: %q", result.Cashier.Name)
	}
}

func TestCheckoutRejectsInsufficientPayment(t *testing.T) {
	repo := &fakeSaleRepo{
		create: func(*model.Sale, *model.AuditLog) error {
			t.Fatal("tidak boleh menyimpan kalau uang kurang")
			return nil
		},
	}
	svc := service.NewSaleService(repo, catalogProducts())

	_, err := svc.Checkout(context.Background(), 1, "Sari", dto.CheckoutRequest{
		PaidAmount: moneyPtr(t, "10000"),
		Items:      []dto.CheckoutItem{{ProductID: 1, Quantity: 1}},
	})
	assertFieldError(t, err, apperr.KindValidation, "paid_amount")
}

func TestCheckoutRejectsInactiveProduct(t *testing.T) {
	svc := service.NewSaleService(&fakeSaleRepo{}, catalogProducts())

	_, err := svc.Checkout(context.Background(), 1, "Sari", dto.CheckoutRequest{
		PaidAmount: moneyPtr(t, "10000"),
		Items:      []dto.CheckoutItem{{ProductID: 3, Quantity: 1}},
	})
	assertFieldError(t, err, apperr.KindValidation, "items")
}

func TestCheckoutRejectsDuplicateProduct(t *testing.T) {
	svc := service.NewSaleService(&fakeSaleRepo{}, catalogProducts())

	_, err := svc.Checkout(context.Background(), 1, "Sari", dto.CheckoutRequest{
		PaidAmount: moneyPtr(t, "100000"),
		Items: []dto.CheckoutItem{
			{ProductID: 1, Quantity: 1},
			{ProductID: 1, Quantity: 2},
		},
	})
	assertFieldError(t, err, apperr.KindValidation, "items")
}

func TestCheckoutRejectsUnknownProduct(t *testing.T) {
	svc := service.NewSaleService(&fakeSaleRepo{}, catalogProducts())

	_, err := svc.Checkout(context.Background(), 1, "Sari", dto.CheckoutRequest{
		PaidAmount: moneyPtr(t, "100000"),
		Items:      []dto.CheckoutItem{{ProductID: 99, Quantity: 1}},
	})
	assertFieldError(t, err, apperr.KindValidation, "items")
}

func TestSummaryUsesRealSales(t *testing.T) {
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 10, 0, 0, 0, time.Local)
	yesterday := today.AddDate(0, 0, -1)

	repo := &fakeSaleRepo{
		listSince: func(time.Time) ([]model.Sale, error) {
			return []model.Sale{
				{ID: 1, Total: decimal.RequireFromString("50000"), CreatedAt: today},
				{ID: 2, Total: decimal.RequireFromString("30000"), CreatedAt: today.Add(time.Hour)},
				{ID: 3, Total: decimal.RequireFromString("20000"), CreatedAt: yesterday},
			}, nil
		},
		popular: func(time.Time, int) ([]repository.PopularRow, error) {
			return []repository.PopularRow{{ProductID: 1, Name: "Cafe Latte", Quantity: 5}}, nil
		},
		list: func(repository.SaleFilter) ([]model.Sale, int64, error) {
			return []model.Sale{{ID: 1, Total: decimal.RequireFromString("50000"), CreatedAt: today}}, 1, nil
		},
	}
	products := catalogProducts()
	products.countActive = func() (int64, error) { return 12, nil }

	svc := service.NewSaleService(repo, products)
	summary, err := svc.Summary(context.Background(), 7)
	if err != nil {
		t.Fatalf("tidak boleh error: %v", err)
	}

	if len(summary.Days) != 7 {
		t.Fatalf("harus 7 hari, dapat %d", len(summary.Days))
	}
	if !summary.TodayTotal.Decimal().Equal(decimal.RequireFromString("80000")) {
		t.Fatalf("total hari ini salah: %s", summary.TodayTotal.Decimal())
	}
	if summary.TodayOrders != 2 {
		t.Fatalf("jumlah pesanan hari ini salah: %d", summary.TodayOrders)
	}
	if !summary.TodayAverage.Decimal().Equal(decimal.RequireFromString("40000")) {
		t.Fatalf("rata-rata salah: %s", summary.TodayAverage.Decimal())
	}
	if summary.ActiveProducts != 12 {
		t.Fatalf("jumlah produk aktif salah: %d", summary.ActiveProducts)
	}
	if len(summary.Popular) != 1 || len(summary.Recent) != 1 {
		t.Fatalf("popular/recent tidak terisi: %+v", summary)
	}
}
