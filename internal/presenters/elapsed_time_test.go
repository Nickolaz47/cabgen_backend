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
		{Step: models.StepFastQC, AverageDuration: 12.5},
		{Step: models.StepBakta, AverageDuration: 95.0},
	}

	resp := presenters.ToStepElapsedTimeResponse(&items[0])
	assert.Equal(t, models.StepFastQC, resp.Step)
	assert.Equal(t, 12.5, resp.AverageDuration)

	resps := presenters.ToStepElapsedTimeResponses(items)
	assert.Len(t, resps, 2)
	assert.Equal(t, models.StepBakta, resps[1].Step)
	assert.Equal(t, 95.0, resps[1].AverageDuration)
}
