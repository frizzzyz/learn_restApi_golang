package service

import (
	"context"

	"pos-api/internal/apperr"
	"pos-api/internal/dto"
	"pos-api/internal/model"
	"pos-api/internal/repository"
)

type TableService struct {
	tables repository.TableRepository
}

func NewTableService(tables repository.TableRepository) *TableService {
	return &TableService{tables: tables}
}

func (s *TableService) List(ctx context.Context) ([]dto.TableResponse, error) {
	tables, err := s.tables.List(ctx)
	if err != nil {
		return nil, err
	}

	items := make([]dto.TableResponse, 0, len(tables))
	for i := range tables {
		items = append(items, dto.NewTableResponse(&tables[i]))
	}
	return items, nil
}

func (s *TableService) SetStatus(ctx context.Context, id uint64, req dto.UpdateTableStatusRequest) (dto.TableResponse, error) {
	if !model.IsTableStatus(req.Status) {
		return dto.TableResponse{}, apperr.Validation(
			"validasi gagal",
			apperr.Field{Field: "status", Message: "status meja tidak dikenal"},
		)
	}

	table, err := s.tables.UpdateStatus(ctx, id, req.Status)
	if err != nil {
		return dto.TableResponse{}, err
	}
	return dto.NewTableResponse(table), nil
}
