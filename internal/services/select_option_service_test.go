package services_test

import (
	"context"
	"errors"
	"testing"

	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/services"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils/mocks"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestSelectOptionFindAllFormSelects(t *testing.T) {
	labID := uuid.New()
	seqID := uuid.New()
	hsID := uuid.New()
	originID := uuid.New()
	microID := uuid.New()
	sourceID := uuid.New()

	labs := []models.Laboratory{{ID: labID, Name: "LACEN/RJ"}}
	seqs := []models.Sequencer{{ID: seqID, Brand: "Illumina"}}
	hss := []models.HealthService{{ID: hsID, Name: "Hospital Central"}}
	origins := []models.Origin{{ID: originID, Names: models.JSONMap{"en": "Human", "pt": "Humano"}}}
	micros := []models.Microorganism{{ID: microID, Species: "Escherichia coli", Variety: models.JSONMap{"en": "", "pt": ""}}}
	sources := []models.SampleSource{{ID: sourceID, Names: models.JSONMap{"en": "Aspirated", "pt": "Aspirado"}}}

	labRepo := &mocks.MockLaboratoryRepository{
		GetActiveLaboratoriesFunc: func(ctx context.Context) ([]models.Laboratory, error) {
			return labs, nil
		},
	}
	seqRepo := &mocks.MockSequencerRepository{
		GetActiveSequencersFunc: func(ctx context.Context) ([]models.Sequencer, error) {
			return seqs, nil
		},
	}
	hsRepo := &mocks.MockHealthServiceRepository{
		GetActiveHealthServicesFunc: func(ctx context.Context) ([]models.HealthService, error) {
			return hss, nil
		},
	}
	originRepo := &mocks.MockOriginRepository{
		GetActiveOriginsFunc: func(ctx context.Context) ([]models.Origin, error) {
			return origins, nil
		},
	}
	microRepo := &mocks.MockMicroorganismRepository{
		GetActiveMicroorganismsFunc: func(ctx context.Context) ([]models.Microorganism, error) {
			return micros, nil
		},
	}
	sourceRepo := &mocks.MockSampleSourceRepository{
		GetActiveSampleSourcesFunc: func(ctx context.Context) ([]models.SampleSource, error) {
			return sources, nil
		},
	}

	expected := &models.FormSelects{
		Laboratories:   labs,
		Sequencers:     seqs,
		HealthServices: hss,
		Origins:        origins,
		Microorganisms: micros,
		SampleSources:  sources,
	}

	t.Run("Success", func(t *testing.T) {
		svc := services.NewSelectOptionsService(
			labRepo, seqRepo, hsRepo, originRepo, microRepo, sourceRepo)

		result, err := svc.FindAllFormSelects(context.Background())

		assert.NoError(t, err)
		assert.Equal(t, expected, result)
	})

	t.Run("Error", func(t *testing.T) {
		errRepo := &mocks.MockLaboratoryRepository{
			GetActiveLaboratoriesFunc: func(ctx context.Context) ([]models.Laboratory, error) {
				return nil, errors.New("database error")
			},
		}
		svc := services.NewSelectOptionsService(
			errRepo, seqRepo, hsRepo, originRepo, microRepo, sourceRepo)

		result, err := svc.FindAllFormSelects(context.Background())

		assert.Error(t, err)
		assert.Nil(t, result)
	})
}
