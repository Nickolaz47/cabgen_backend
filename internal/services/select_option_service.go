package services

import (
	"context"

	"github.com/CABGenOrg/cabgen_backend/internal/models"
)

type SelectOptionsService struct {
	laboratoryRepo    LaboratoryRepository
	sequencerRepo     SequencerRepository
	healthServiceRepo HealthServiceRepository
	originRepo        OriginRepository
	microorganismRepo MicroorganismRepository
	sampleSourceRepo  SampleSourceRepository
}

func NewSelectOptionsService(
	laboratoryRepo LaboratoryRepository,
	sequencerRepo SequencerRepository,
	healthServiceRepo HealthServiceRepository,
	originRepo OriginRepository,
	microorganismRepo MicroorganismRepository,
	sampleSourceRepo SampleSourceRepository,
) *SelectOptionsService {
	return &SelectOptionsService{
		laboratoryRepo:    laboratoryRepo,
		sequencerRepo:     sequencerRepo,
		healthServiceRepo: healthServiceRepo,
		originRepo:        originRepo,
		microorganismRepo: microorganismRepo,
		sampleSourceRepo:  sampleSourceRepo,
	}
}

func (s *SelectOptionsService) FindAllFormSelects(ctx context.Context) (
	*models.FormSelects, error) {
	labs, err := s.laboratoryRepo.GetActiveLaboratories(ctx)
	if err != nil {
		return nil, err
	}

	sequencers, err := s.sequencerRepo.GetActiveSequencers(ctx)
	if err != nil {
		return nil, err
	}

	healthServices, err := s.healthServiceRepo.GetActiveHealthServices(ctx)
	if err != nil {
		return nil, err
	}

	origins, err := s.originRepo.GetActiveOrigins(ctx)
	if err != nil {
		return nil, err
	}

	micros, err := s.microorganismRepo.GetActiveMicroorganisms(ctx)
	if err != nil {
		return nil, err
	}

	sources, err := s.sampleSourceRepo.GetActiveSampleSources(ctx)
	if err != nil {
		return nil, err
	}

	return &models.FormSelects{
		Laboratories:   labs,
		Sequencers:     sequencers,
		HealthServices: healthServices,
		Origins:        origins,
		Microorganisms: micros,
		SampleSources:  sources,
	}, nil
}
