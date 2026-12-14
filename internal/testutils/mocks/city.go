package mocks

import "context"

type MockCityService struct {
	FindAllFunc func(ctx context.Context) ([]string, error)
}

func (s *MockCityService) FindAll(ctx context.Context) ([]string, error) {
	if s.FindAllFunc != nil {
		return s.FindAllFunc(ctx)
	}

	return nil, nil
}
