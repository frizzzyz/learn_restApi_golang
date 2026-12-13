package service_test

import (
	"context"
	"errors"
	"testing"

	"pos-api/internal/apperr"
	"pos-api/internal/dto"
	"pos-api/internal/model"
	"pos-api/internal/service"
)

type fakeTableRepo struct {
	tables []model.DiningTable
	update func(uint64, string) (*model.DiningTable, error)
}

func (f *fakeTableRepo) Create(_ context.Context, table *model.DiningTable) error {
	table.ID = uint64(len(f.tables) + 1)
	f.tables = append(f.tables, *table)
	return nil
}

func (f *fakeTableRepo) List(_ context.Context) ([]model.DiningTable, error) {
	return f.tables, nil
}

func (f *fakeTableRepo) FindByID(_ context.Context, id uint64) (*model.DiningTable, error) {
	for i := range f.tables {
		if f.tables[i].ID == id {
			return &f.tables[i], nil
		}
	}
	return nil, apperr.NotFound("meja tidak ditemukan")
}

func (f *fakeTableRepo) UpdateStatus(_ context.Context, id uint64, status string) (*model.DiningTable, error) {
	if f.update == nil {
		return nil, apperr.NotFound("meja tidak ditemukan")
	}
	return f.update(id, status)
}

func TestTableServiceRejectsUnknownStatus(t *testing.T) {
	svc := service.NewTableService(&fakeTableRepo{})

	_, err := svc.SetStatus(context.Background(), 1, dto.UpdateTableStatusRequest{Status: "rusak"})
	var appErr *apperr.Error
	if !errors.As(err, &appErr) || appErr.Kind != apperr.KindValidation {
		t.Fatalf("status tidak dikenal harus ditolak sebagai validasi, dapat: %v", err)
	}
}

func TestTableServiceUpdatesStatus(t *testing.T) {
	repo := &fakeTableRepo{}
	repo.update = func(id uint64, status string) (*model.DiningTable, error) {
		return &model.DiningTable{ID: id, Name: "Meja 01", Capacity: 2, Status: status}, nil
	}
	svc := service.NewTableService(repo)

	result, err := svc.SetStatus(context.Background(), 1, dto.UpdateTableStatusRequest{Status: model.TableStatusMaintenance})
	if err != nil {
		t.Fatalf("status valid harus tersimpan: %v", err)
	}
	if result.Status != model.TableStatusMaintenance {
		t.Fatalf("status hasil = %q, ingin %q", result.Status, model.TableStatusMaintenance)
	}
	if result.Name != "Meja 01" {
		t.Fatalf("nama meja = %q, ingin Meja 01", result.Name)
	}
}
