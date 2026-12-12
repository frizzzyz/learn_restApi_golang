package service

import (
	"context"
	"net/mail"
	"strings"
	"unicode/utf8"

	"pos-api/internal/apperr"
	"pos-api/internal/dto"
	"pos-api/internal/model"
	"pos-api/internal/repository"
	"pos-api/internal/security"
)

type UserService struct {
	users repository.UserRepository
}

func NewUserService(users repository.UserRepository) *UserService {
	return &UserService{users: users}
}

func (s *UserService) Create(ctx context.Context, req dto.CreateUserRequest) (dto.UserResponse, error) {
	name := strings.TrimSpace(req.Name)
	if n := utf8.RuneCountInString(name); n < 2 || n > 80 {
		return dto.UserResponse{}, apperr.Validation(
			"validasi gagal",
			apperr.Field{Field: "name", Message: "nama harus 2 sampai 80 karakter"},
		)
	}

	email, err := normalizeEmail(req.Email)
	if err != nil {
		return dto.UserResponse{}, err
	}

	if len(req.Password) < 8 || len(req.Password) > 128 {
		return dto.UserResponse{}, apperr.Validation(
			"validasi gagal",
			apperr.Field{Field: "password", Message: "kata sandi harus 8 sampai 128 karakter"},
		)
	}

	roleName := strings.ToLower(strings.TrimSpace(req.Role))
	if !knownRole(roleName) {
		return dto.UserResponse{}, apperr.Validation(
			"validasi gagal",
			apperr.Field{Field: "role", Message: "role harus owner, admin, atau cashier"},
		)
	}

	role, err := s.users.FindRoleByName(ctx, roleName)
	if err != nil {
		return dto.UserResponse{}, err
	}

	existing, err := s.users.FindByEmail(ctx, email)
	if err != nil {
		return dto.UserResponse{}, err
	}
	if existing != nil {
		return dto.UserResponse{}, apperr.Conflict(
			"email sudah dipakai",
			apperr.Field{Field: "email", Message: "email sudah dipakai"},
		)
	}

	hash, err := security.HashPassword(req.Password)
	if err != nil {
		return dto.UserResponse{}, err
	}

	user := &model.User{
		RoleID:       role.ID,
		Role:         role,
		Name:         name,
		Email:        email,
		PasswordHash: hash,
		IsActive:     true,
	}
	if err := s.users.Create(ctx, user); err != nil {
		return dto.UserResponse{}, err
	}
	return dto.NewUserResponse(user), nil
}

func (s *UserService) List(ctx context.Context, filter dto.UserFilter) (dto.Page[dto.UserResponse], error) {
	filter.Normalize()

	users, total, err := s.users.List(ctx, repository.UserFilter{
		Search:   strings.TrimSpace(filter.Search),
		Role:     strings.ToLower(strings.TrimSpace(filter.Role)),
		IsActive: filter.IsActive,
		Page:     filter.Page,
		Limit:    filter.Limit,
	})
	if err != nil {
		return dto.Page[dto.UserResponse]{}, err
	}

	items := make([]dto.UserResponse, 0, len(users))
	for i := range users {
		items = append(items, dto.NewUserResponse(&users[i]))
	}

	return dto.Page[dto.UserResponse]{
		Items: items,
		Meta:  dto.NewPageMeta(filter.PageQuery, total),
	}, nil
}

func (s *UserService) SetActive(ctx context.Context, actorID, targetID uint64, active bool) (dto.UserResponse, error) {
	if actorID == targetID && !active {
		return dto.UserResponse{}, apperr.Validation(
			"validasi gagal",
			apperr.Field{Field: "is_active", Message: "tidak bisa menonaktifkan akun sendiri"},
		)
	}

	user, err := s.users.FindByID(ctx, targetID)
	if err != nil {
		return dto.UserResponse{}, err
	}
	if user.IsActive == active {
		return dto.NewUserResponse(user), nil
	}

	if !active && user.Role != nil && user.Role.Name == model.RoleOwner {
		others, err := s.users.CountActiveOwnersExcept(ctx, targetID)
		if err != nil {
			return dto.UserResponse{}, err
		}
		if others == 0 {
			return dto.UserResponse{}, apperr.Conflict(
				"harus ada minimal satu owner aktif",
				apperr.Field{Field: "is_active", Message: "owner aktif terakhir tidak boleh dinonaktifkan"},
			)
		}
	}

	user.IsActive = active
	if err := s.users.UpdateStatus(ctx, user); err != nil {
		return dto.UserResponse{}, err
	}
	return dto.NewUserResponse(user), nil
}

func normalizeEmail(raw string) (string, error) {
	email := strings.ToLower(strings.TrimSpace(raw))
	parsed, err := mail.ParseAddress(email)
	if err != nil || parsed.Address != email {
		return "", apperr.Validation(
			"validasi gagal",
			apperr.Field{Field: "email", Message: "format email tidak valid"},
		)
	}
	return email, nil
}

func knownRole(name string) bool {
	switch name {
	case model.RoleOwner, model.RoleAdmin, model.RoleCashier:
		return true
	default:
		return false
	}
}
