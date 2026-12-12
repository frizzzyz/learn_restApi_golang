package service_test

import (
	"context"
	"testing"

	"pos-api/internal/apperr"
	"pos-api/internal/model"
	"pos-api/internal/service"
)

func TestDeactivateUserBlocksSelf(t *testing.T) {
	repo := &fakeUserRepo{
		findByID: func(id uint64) (*model.User, error) {
			return &model.User{ID: id, IsActive: true}, nil
		},
	}
	svc := service.NewUserService(repo)

	_, err := svc.SetActive(context.Background(), 1, 1, false)
	assertFieldError(t, err, apperr.KindValidation, "is_active")
}

func TestDeactivateLastActiveOwnerBlocked(t *testing.T) {
	repo := &fakeUserRepo{
		findByID: func(id uint64) (*model.User, error) {
			return &model.User{ID: id, IsActive: true, Role: &model.Role{Name: model.RoleOwner}}, nil
		},
		countOwners: func(uint64) (int64, error) { return 0, nil },
		updateStatus: func(*model.User) error {
			t.Fatal("tidak boleh menulis kalau owner aktif terakhir")
			return nil
		},
	}
	svc := service.NewUserService(repo)

	_, err := svc.SetActive(context.Background(), 1, 2, false)
	assertFieldError(t, err, apperr.KindConflict, "is_active")
}

func TestDeactivateCashierSucceeds(t *testing.T) {
	var saved *model.User
	repo := &fakeUserRepo{
		findByID: func(id uint64) (*model.User, error) {
			return &model.User{ID: id, Name: "Sari", IsActive: true, Role: &model.Role{Name: model.RoleCashier}}, nil
		},
		updateStatus: func(u *model.User) error {
			saved = u
			return nil
		},
	}
	svc := service.NewUserService(repo)

	result, err := svc.SetActive(context.Background(), 1, 2, false)
	if err != nil {
		t.Fatalf("tidak boleh error: %v", err)
	}
	if saved == nil || saved.IsActive {
		t.Fatal("pengguna harus disimpan dengan is_active=false")
	}
	if result.IsActive {
		t.Fatal("response harus menunjukkan pengguna nonaktif")
	}
}

func TestDeactivateOtherOwnerAllowedWhenAnotherRemains(t *testing.T) {
	repo := &fakeUserRepo{
		findByID: func(id uint64) (*model.User, error) {
			return &model.User{ID: id, IsActive: true, Role: &model.Role{Name: model.RoleOwner}}, nil
		},
		countOwners: func(uint64) (int64, error) { return 1, nil },
	}
	svc := service.NewUserService(repo)

	if _, err := svc.SetActive(context.Background(), 1, 2, false); err != nil {
		t.Fatalf("harus boleh kalau masih ada owner lain: %v", err)
	}
}
