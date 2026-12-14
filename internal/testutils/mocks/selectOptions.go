package mocks

import (
	"context"

	"github.com/CABGenOrg/cabgen_backend/internal/models"
)

type MockSelectOptionsService struct {
	FindAllFormSelectsFunc func(ctx context.Context) (*models.FormSelects, error)
}

func (s *MockSelectOptionsService) FindAllFormSelects(ctx context.Context) (
	*models.FormSelects, error) {
	if s.FindAllFormSelectsFunc != nil {
		return s.FindAllFormSelectsFunc(ctx)
	}

	return nil, nil
}
