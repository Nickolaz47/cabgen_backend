package mocks

import (
	"context"

	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/google/uuid"
)

type MockElapsedTimeRepository struct {
	GetElapsedTimesFunc                 func(ctx context.Context) ([]models.ElapsedTime, error)
	GetElapsedTimesByStepFunc           func(ctx context.Context, step models.AnalysisStep) ([]models.ElapsedTime, error)
	GetElapsedTimesByAnalysisIDFunc     func(ctx context.Context, analysisID uuid.UUID) ([]models.ElapsedTime, error)
	GetElapsedTimeByIDFunc              func(ctx context.Context, id uuid.UUID) (*models.ElapsedTime, error)
	GetTotalElapsedTimeByAnalysisIDFunc func(ctx context.Context, analysisID uuid.UUID) (int64, error)
	GetElapsedTimeStatsByStepFunc       func(ctx context.Context, step models.AnalysisStep) ([]models.StepElapsedTime, error)
	CreateElapsedTimeFunc               func(ctx context.Context, elapsedTime *models.ElapsedTime) error
	UpdateElapsedTimeFunc               func(ctx context.Context, elapsedTime *models.ElapsedTime) error
	DeleteElapsedTimeFunc               func(ctx context.Context, elapsedTime *models.ElapsedTime) error
}

func (m *MockElapsedTimeRepository) GetElapsedTimes(ctx context.Context) ([]models.ElapsedTime, error) {
	if m.GetElapsedTimesFunc != nil {
		return m.GetElapsedTimesFunc(ctx)
	}
	return nil, nil
}

func (m *MockElapsedTimeRepository) GetElapsedTimesByStep(
	ctx context.Context, step models.AnalysisStep,
) ([]models.ElapsedTime, error) {
	if m.GetElapsedTimesByStepFunc != nil {
		return m.GetElapsedTimesByStepFunc(ctx, step)
	}
	return nil, nil
}

func (m *MockElapsedTimeRepository) GetElapsedTimesByAnalysisID(
	ctx context.Context, analysisID uuid.UUID,
) ([]models.ElapsedTime, error) {
	if m.GetElapsedTimesByAnalysisIDFunc != nil {
		return m.GetElapsedTimesByAnalysisIDFunc(ctx, analysisID)
	}
	return nil, nil
}

func (m *MockElapsedTimeRepository) GetElapsedTimeByID(
	ctx context.Context, id uuid.UUID,
) (*models.ElapsedTime, error) {
	if m.GetElapsedTimeByIDFunc != nil {
		return m.GetElapsedTimeByIDFunc(ctx, id)
	}
	return nil, nil
}

func (m *MockElapsedTimeRepository) GetTotalElapsedTimeByAnalysisID(
	ctx context.Context, analysisID uuid.UUID,
) (int64, error) {
	if m.GetTotalElapsedTimeByAnalysisIDFunc != nil {
		return m.GetTotalElapsedTimeByAnalysisIDFunc(ctx, analysisID)
	}
	return 0, nil
}

func (m *MockElapsedTimeRepository) GetElapsedTimeStatsByStep(
	ctx context.Context, step models.AnalysisStep,
) ([]models.StepElapsedTime, error) {
	if m.GetElapsedTimeStatsByStepFunc != nil {
		return m.GetElapsedTimeStatsByStepFunc(ctx, step)
	}
	return nil, nil
}

func (m *MockElapsedTimeRepository) CreateElapsedTime(
	ctx context.Context, elapsedTime *models.ElapsedTime,
) error {
	if m.CreateElapsedTimeFunc != nil {
		return m.CreateElapsedTimeFunc(ctx, elapsedTime)
	}
	return nil
}

func (m *MockElapsedTimeRepository) UpdateElapsedTime(
	ctx context.Context, elapsedTime *models.ElapsedTime,
) error {
	if m.UpdateElapsedTimeFunc != nil {
		return m.UpdateElapsedTimeFunc(ctx, elapsedTime)
	}
	return nil
}

func (m *MockElapsedTimeRepository) DeleteElapsedTime(
	ctx context.Context, elapsedTime *models.ElapsedTime,
) error {
	if m.DeleteElapsedTimeFunc != nil {
		return m.DeleteElapsedTimeFunc(ctx, elapsedTime)
	}
	return nil
}

type MockElapsedTimeService struct {
	FindAllFunc              func(ctx context.Context) ([]models.ElapsedTime, error)
	FindByStepFunc           func(ctx context.Context, step models.AnalysisStep) ([]models.ElapsedTime, error)
	FindByAnalysisIDFunc     func(ctx context.Context, analysisID uuid.UUID) ([]models.ElapsedTime, error)
	FindByIDFunc             func(ctx context.Context, id uuid.UUID) (*models.ElapsedTime, error)
	GetTotalByAnalysisIDFunc func(ctx context.Context, analysisID uuid.UUID) (int64, error)
	GetStatsByStepFunc       func(ctx context.Context, step models.AnalysisStep) ([]models.StepElapsedTime, error)
	DeleteFunc               func(ctx context.Context, id uuid.UUID) error
}

func (m *MockElapsedTimeService) FindAll(ctx context.Context) ([]models.ElapsedTime, error) {
	if m.FindAllFunc != nil {
		return m.FindAllFunc(ctx)
	}
	return nil, nil
}

func (m *MockElapsedTimeService) FindByStep(
	ctx context.Context, step models.AnalysisStep,
) ([]models.ElapsedTime, error) {
	if m.FindByStepFunc != nil {
		return m.FindByStepFunc(ctx, step)
	}
	return nil, nil
}

func (m *MockElapsedTimeService) FindByAnalysisID(
	ctx context.Context, analysisID uuid.UUID,
) ([]models.ElapsedTime, error) {
	if m.FindByAnalysisIDFunc != nil {
		return m.FindByAnalysisIDFunc(ctx, analysisID)
	}
	return nil, nil
}

func (m *MockElapsedTimeService) FindByID(
	ctx context.Context, id uuid.UUID,
) (*models.ElapsedTime, error) {
	if m.FindByIDFunc != nil {
		return m.FindByIDFunc(ctx, id)
	}
	return nil, nil
}

func (m *MockElapsedTimeService) GetTotalByAnalysisID(
	ctx context.Context, analysisID uuid.UUID,
) (int64, error) {
	if m.GetTotalByAnalysisIDFunc != nil {
		return m.GetTotalByAnalysisIDFunc(ctx, analysisID)
	}
	return 0, nil
}

func (m *MockElapsedTimeService) GetStatsByStep(
	ctx context.Context, step models.AnalysisStep,
) ([]models.StepElapsedTime, error) {
	if m.GetStatsByStepFunc != nil {
		return m.GetStatsByStepFunc(ctx, step)
	}
	return nil, nil
}

func (m *MockElapsedTimeService) Delete(ctx context.Context, id uuid.UUID) error {
	if m.DeleteFunc != nil {
		return m.DeleteFunc(ctx, id)
	}
	return nil
}
