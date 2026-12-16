package presenters_test

import (
	"testing"

	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/presenters"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestToElapsedTimeResponse(t *testing.T) {
	id := uuid.New()
	analysisID := uuid.New()

	e := models.ElapsedTime{
		ID:         id,
		Step:       models.StepUnicycler,
		Duration:   142,
		AnalysisID: &analysisID,
	}

	resp := presenters.ToElapsedTimeResponse(&e)
	assert.Equal(t, id, resp.ID)
	assert.Equal(t, models.StepUnicycler, resp.Step)
	assert.Equal(t, int64(142), resp.Duration)
	if assert.NotNil(t, resp.AnalysisID) {
		assert.Equal(t, analysisID, *resp.AnalysisID)
	}

	eNil := models.ElapsedTime{
		ID:       id,
		Step:     models.StepFastQC,
		Duration: 15,
	}
	respNil := presenters.ToElapsedTimeResponse(&eNil)
	assert.Nil(t, respNil.AnalysisID)

	resps := presenters.ToElapsedTimeResponses([]models.ElapsedTime{e, eNil})
	assert.Len(t, resps, 2)
	assert.Equal(t, id, resps[0].ID)
	assert.Nil(t, resps[1].AnalysisID)
}

func TestToStepElapsedTimeResponse(t *testing.T) {
	items := []models.StepElapsedTime{
		{
			Step:            models.StepFastQC,
			TotalRuns:       10,
			AverageDuration: 12.5,
			MinDuration:     8,
			MaxDuration:     20,
			P50Duration:     12.0,
			P95Duration:     19.0,
			P99Duration:     19.8,
		},
		{
			Step:            models.StepBakta,
			TotalRuns:       5,
			AverageDuration: 95.0,
			MinDuration:     70,
			MaxDuration:     120,
			P50Duration:     92.0,
			P95Duration:     118.0,
			P99Duration:     119.6,
		},
	}

	resp := presenters.ToStepElapsedTimeResponse(&items[0])
	assert.Equal(t, models.StepFastQC, resp.Step)
	assert.Equal(t, int64(10), resp.TotalRuns)
	assert.Equal(t, 12.5, resp.AverageDuration)
	assert.Equal(t, int64(8), resp.MinDuration)
	assert.Equal(t, int64(20), resp.MaxDuration)
	assert.Equal(t, 12.0, resp.P50Duration)
	assert.Equal(t, 19.0, resp.P95Duration)
	assert.Equal(t, 19.8, resp.P99Duration)

	resps := presenters.ToStepElapsedTimeResponses(items)
	assert.Len(t, resps, 2)
	assert.Equal(t, models.StepBakta, resps[1].Step)
	assert.Equal(t, int64(5), resps[1].TotalRuns)
	assert.Equal(t, 118.0, resps[1].P95Duration)
}

func TestToTotalElapsedTimeResponse(t *testing.T) {
	analysisID := uuid.New()

	resp := presenters.ToTotalElapsedTimeResponse(analysisID, 420)
	assert.Equal(t, analysisID, resp.AnalysisID)
	assert.Equal(t, int64(420), resp.TotalDuration)
}
