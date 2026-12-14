package presenters_test

import (
	"testing"

	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/presenters"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestToSequencerAdminTableResponse(t *testing.T) {
	sequencer := models.Sequencer{
		ID:       uuid.New(),
		Brand:    "Illumina",
		Model:    "MySeq",
		IsActive: true,
	}

	expected := presenters.SequencerAdminTableResponse{
		ID:       sequencer.ID,
		Model:    sequencer.Model,
		Brand:    sequencer.Brand,
		IsActive: sequencer.IsActive,
	}
	result := presenters.ToSequencerAdminTableResponse(&sequencer)

	assert.Equal(t, expected, result)
}
