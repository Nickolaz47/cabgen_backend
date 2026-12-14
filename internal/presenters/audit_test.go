package presenters_test

import (
	"testing"
	"time"

	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/presenters"
	testmodels "github.com/CABGenOrg/cabgen_backend/internal/testutils/models"
	"github.com/stretchr/testify/assert"
)

func TestToAuditResponse(t *testing.T) {
	audit := testmodels.NewAudit(models.AuditEventLogin, "10.0.0.1",
		`{"email":"user@example.com"}`, 200)

	expected := presenters.AuditResponse{
		ID:        audit.ID,
		Event:     audit.Event,
		Source:    audit.Source,
		Status:    audit.Status,
		Metadata:  *audit.Metadata,
		CreatedAt: audit.CreatedAt.Format(time.RFC3339),
		Username:  audit.User.Username,
	}
	result := presenters.ToAuditResponse(&audit)

	assert.Equal(t, expected, result)
}

func TestToAuditResponseWithoutUser(t *testing.T) {
	audit := testmodels.NewAudit(models.AuditEventLoginFailed, "10.0.0.1",
		"{}", 401)
	audit.User = nil

	result := presenters.ToAuditResponse(&audit)

	assert.Empty(t, result.Username)
}

func TestAuditEventSelectOptions(t *testing.T) {
	opts := presenters.AuditEventSelectOptions()

	assert.Len(t, opts, len(models.AuditEvents))

	seen := make(map[string]bool)
	for _, opt := range opts {
		assert.Equal(t, opt.Value, opt.Label)

		assert.False(t, seen[opt.Value],
			"duplicated event in select options: %s", opt.Value)
		seen[opt.Value] = true
	}
}
