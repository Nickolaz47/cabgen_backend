package admin_test

import (
	"net/http"
	"testing"

	"github.com/CABGenOrg/cabgen_backend/internal/handlers/admin/analysis"
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/admin/audit"
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/admin/country"
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/admin/elapsedtime"
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/admin/email"
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/admin/healthservice"
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/admin/laboratory"
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/admin/metrics"
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/admin/microorganism"
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/admin/origin"
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/admin/samplesource"
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/admin/sequencer"
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/admin/ticket"
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/admin/user"
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/common/sample"
	"github.com/CABGenOrg/cabgen_backend/internal/middlewares"
	"github.com/CABGenOrg/cabgen_backend/internal/routes/admin"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestSetupAdminAnalysisRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	assert.NotPanics(t, func() {
		admin.SetupAdminAnalysisRoutes(r.Group("/api/admin"),
			&analysis.AdminAnalysisHandler{}, middlewares.PlatformStatusConfig{})
	})

	// Group middleware: middlewares.AnalysisDisabledMiddleware
	testutils.AssertRoutes(t, r, []testutils.ExpectedRoute{
		{Method: http.MethodGet, Path: "/api/admin/analyses"},                           // query: ?page=&originCode=&type=&username=
		{Method: http.MethodGet, Path: "/api/admin/analyses/:analysisId"},               // path: analysisId (UUID)
		{Method: http.MethodGet, Path: "/api/admin/analyses/:analysisId/:fastqcReport"}, // path: fastqcReport (read1|read2)
		{Method: http.MethodGet, Path: "/api/admin/analyses/:analysisId/download/zip"},
		{Method: http.MethodPost, Path: "/api/admin/analyses"},
		{Method: http.MethodPost, Path: "/api/admin/analyses/batch"},
		{Method: http.MethodPost, Path: "/api/admin/analyses/download/tsv"},
		{Method: http.MethodPost, Path: "/api/admin/analyses/download/dashboard"},
		{Method: http.MethodPut, Path: "/api/admin/analyses/:analysisId"},
		{Method: http.MethodDelete, Path: "/api/admin/analyses/:analysisId"},
	})
}

func TestSetupAdminAuditRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	assert.NotPanics(t, func() {
		admin.SetupAdminAuditRoutes(r.Group("/api/admin"),
			&audit.AdminAuditHandler{})
	})

	testutils.AssertRoutes(t, r, []testutils.ExpectedRoute{
		{Method: http.MethodGet, Path: "/api/admin/audit"}, // query: ?event=&source=&status=&date=&user=
		{Method: http.MethodGet, Path: "/api/admin/audit/select-options"},
	})
}

func TestSetupAdminCountryRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	assert.NotPanics(t, func() {
		admin.SetupAdminCountryRoutes(r.Group("/api/admin"),
			&country.AdminCountryHandler{})
	})

	testutils.AssertRoutes(t, r, []testutils.ExpectedRoute{
		{Method: http.MethodGet, Path: "/api/admin/countries"},
		{Method: http.MethodGet, Path: "/api/admin/countries/:code"},
		{Method: http.MethodGet, Path: "/api/admin/countries/search"}, // query: ?name=
		{Method: http.MethodPost, Path: "/api/admin/countries"},
		{Method: http.MethodPut, Path: "/api/admin/countries/:code"},
		{Method: http.MethodDelete, Path: "/api/admin/countries/:code"},
	})
}

func TestSetupAdminElapsedTimeRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	assert.NotPanics(t, func() {
		admin.SetupAdminElapsedTimeRoutes(r.Group("/api/admin"),
			&elapsedtime.AdminElapsedTimeHandler{})
	})

	testutils.AssertRoutes(t, r, []testutils.ExpectedRoute{
		{Method: http.MethodGet, Path: "/api/admin/elapsed-times"},                      // query: ?step=
		{Method: http.MethodGet, Path: "/api/admin/elapsed-times/stats"},                // query: ?step=
		{Method: http.MethodGet, Path: "/api/admin/elapsed-times/analyses/:analysisId"}, // path: analysisId (UUID)
		{Method: http.MethodGet, Path: "/api/admin/elapsed-times/analyses/:analysisId/total"},
		{Method: http.MethodGet, Path: "/api/admin/elapsed-times/:elapsedTimeId"}, // path: elapsedTimeId (UUID)
		{Method: http.MethodDelete, Path: "/api/admin/elapsed-times/:elapsedTimeId"},
	})
}

func TestSetupAdminEmailRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	assert.NotPanics(t, func() {
		admin.SetupAdminEmailRoutes(r.Group("/api/admin"),
			&email.AdminEmailHandler{})
	})

	testutils.AssertRoutes(t, r, []testutils.ExpectedRoute{
		{Method: http.MethodPost, Path: "/api/admin/emails"},
		{Method: http.MethodPost, Path: "/api/admin/emails/users/:userId"},
		{Method: http.MethodPost, Path: "/api/admin/emails/broadcast"},
	})
}

func TestSetupAdminHealthServiceRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	assert.NotPanics(t, func() {
		admin.SetupAdminHealthServiceRoutes(r.Group("/api/admin"),
			&healthservice.AdminHealthServiceHandler{})
	})

	testutils.AssertRoutes(t, r, []testutils.ExpectedRoute{
		{Method: http.MethodGet, Path: "/api/admin/health-services"},
		{Method: http.MethodGet, Path: "/api/admin/health-services/:healthServiceId"},
		{Method: http.MethodGet, Path: "/api/admin/health-services/search"}, // query: ?name=
		{Method: http.MethodPost, Path: "/api/admin/health-services"},
		{Method: http.MethodPut, Path: "/api/admin/health-services/:healthServiceId"},
		{Method: http.MethodDelete, Path: "/api/admin/health-services/:healthServiceId"},
	})
}

func TestSetupAdminLaboratoryRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	assert.NotPanics(t, func() {
		admin.SetupAdminLaboratoryRoutes(r.Group("/api/admin"),
			&laboratory.AdminLaboratoryHandler{})
	})

	testutils.AssertRoutes(t, r, []testutils.ExpectedRoute{
		{Method: http.MethodGet, Path: "/api/admin/laboratories"},
		{Method: http.MethodGet, Path: "/api/admin/laboratories/:laboratoryId"},
		{Method: http.MethodGet, Path: "/api/admin/laboratories/search"}, // query: ?nameOrAbbreviation=
		{Method: http.MethodPost, Path: "/api/admin/laboratories"},
		{Method: http.MethodPut, Path: "/api/admin/laboratories/:laboratoryId"},
		{Method: http.MethodDelete, Path: "/api/admin/laboratories/:laboratoryId"},
	})
}

func TestSetupAdminMetricsRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	assert.NotPanics(t, func() {
		admin.SetupAdminMetricsRoutes(r.Group("/api/admin"),
			&metrics.AdminMetricsHandler{})
	})

	testutils.AssertRoutes(t, r, []testutils.ExpectedRoute{
		{Method: http.MethodGet, Path: "/api/admin/metrics"},
	})
}

func TestSetupAdminMicroorganismRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	assert.NotPanics(t, func() {
		admin.SetupAdminMicroorganismRoutes(r.Group("/api/admin"),
			&microorganism.AdminMicroorganismHandler{})
	})

	testutils.AssertRoutes(t, r, []testutils.ExpectedRoute{
		{Method: http.MethodGet, Path: "/api/admin/microorganisms"},
		{Method: http.MethodGet, Path: "/api/admin/microorganisms/:microorganismId"},
		{Method: http.MethodGet, Path: "/api/admin/microorganisms/search"}, // query: ?species=
		{Method: http.MethodPost, Path: "/api/admin/microorganisms"},
		{Method: http.MethodPut, Path: "/api/admin/microorganisms/:microorganismId"},
		{Method: http.MethodDelete, Path: "/api/admin/microorganisms/:microorganismId"},
	})
}

func TestSetupAdminOriginRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	assert.NotPanics(t, func() {
		admin.SetupAdminOriginRoutes(r.Group("/api/admin"),
			&origin.AdminOriginHandler{})
	})

	testutils.AssertRoutes(t, r, []testutils.ExpectedRoute{
		{Method: http.MethodGet, Path: "/api/admin/origins"},
		{Method: http.MethodGet, Path: "/api/admin/origins/:originId"},
		{Method: http.MethodGet, Path: "/api/admin/origins/search"}, // query: ?name=
		{Method: http.MethodPost, Path: "/api/admin/origins"},
		{Method: http.MethodPut, Path: "/api/admin/origins/:originId"},
		{Method: http.MethodDelete, Path: "/api/admin/origins/:originId"},
	})
}

func TestSetupAdminSampleRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	assert.NotPanics(t, func() {
		admin.SetupAdminSampleRoutes(r.Group("/api/admin"),
			&sample.SampleHandler{})
	})

	testutils.AssertRoutes(t, r, []testutils.ExpectedRoute{
		{Method: http.MethodGet, Path: "/api/admin/samples"}, // query: ?page=&input=
		{Method: http.MethodGet, Path: "/api/admin/samples/:sampleId"},
		{Method: http.MethodPost, Path: "/api/admin/samples"},
		{Method: http.MethodPut, Path: "/api/admin/samples/:sampleId/upload"},
		{Method: http.MethodPut, Path: "/api/admin/samples/:sampleId"},
		{Method: http.MethodDelete, Path: "/api/admin/samples/:sampleId"},
		{Method: http.MethodGet, Path: "/api/admin/samples/download/template"},
		{Method: http.MethodPost, Path: "/api/admin/samples/table"},
	})
}

func TestSetupAdminSampleSourceRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	assert.NotPanics(t, func() {
		admin.SetupAdminSampleSourceRoutes(r.Group("/api/admin"),
			&samplesource.AdminSampleSourceHandler{})
	})

	testutils.AssertRoutes(t, r, []testutils.ExpectedRoute{
		{Method: http.MethodGet, Path: "/api/admin/sample-sources"},
		{Method: http.MethodGet, Path: "/api/admin/sample-sources/:sampleSourceId"},
		{Method: http.MethodGet, Path: "/api/admin/sample-sources/search"}, // query: ?nameOrGroup=
		{Method: http.MethodPost, Path: "/api/admin/sample-sources"},
		{Method: http.MethodPut, Path: "/api/admin/sample-sources/:sampleSourceId"},
		{Method: http.MethodDelete, Path: "/api/admin/sample-sources/:sampleSourceId"},
	})
}

func TestSetupAdminSequencerRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	assert.NotPanics(t, func() {
		admin.SetupAdminSequencerRoutes(r.Group("/api/admin"),
			&sequencer.AdminSequencerHandler{})
	})

	testutils.AssertRoutes(t, r, []testutils.ExpectedRoute{
		{Method: http.MethodGet, Path: "/api/admin/sequencers"},
		{Method: http.MethodGet, Path: "/api/admin/sequencers/:sequencerId"},
		{Method: http.MethodGet, Path: "/api/admin/sequencers/search"}, // query: ?brandOrModel=
		{Method: http.MethodPost, Path: "/api/admin/sequencers"},
		{Method: http.MethodPut, Path: "/api/admin/sequencers/:sequencerId"},
		{Method: http.MethodDelete, Path: "/api/admin/sequencers/:sequencerId"},
	})
}

func TestSetupAdminTicketRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	assert.NotPanics(t, func() {
		admin.SetupAdminTicketRoutes(r.Group("/api/admin"),
			&ticket.AdminTicketHandler{})
	})

	testutils.AssertRoutes(t, r, []testutils.ExpectedRoute{
		{Method: http.MethodGet, Path: "/api/admin/tickets"}, // query: ?status=&admin=
		{Method: http.MethodGet, Path: "/api/admin/tickets/:ticketId"},
		{Method: http.MethodGet, Path: "/api/admin/tickets/:ticketId/messages"},
		{Method: http.MethodPost, Path: "/api/admin/tickets/:ticketId/messages"},
		{Method: http.MethodPut, Path: "/api/admin/tickets/:ticketId/assign"},
		{Method: http.MethodPut, Path: "/api/admin/tickets/:ticketId/resolve"},
		{Method: http.MethodDelete, Path: "/api/admin/tickets/:ticketId"},
	})
}

func TestSetupAdminUserRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	assert.NotPanics(t, func() {
		admin.SetupAdminUserRoutes(r.Group("/api/admin"),
			&user.AdminUserHandler{})
	})

	testutils.AssertRoutes(t, r, []testutils.ExpectedRoute{
		{Method: http.MethodGet, Path: "/api/admin/users"}, // query: ?page=&input=&userRole=&active=
		{Method: http.MethodGet, Path: "/api/admin/users/usernames"},
		{Method: http.MethodGet, Path: "/api/admin/users/:userId"},
		{Method: http.MethodPost, Path: "/api/admin/users"},
		{Method: http.MethodPut, Path: "/api/admin/users/:userId"},
		{Method: http.MethodPatch, Path: "/api/admin/users/:userId/activate"},
		{Method: http.MethodPatch, Path: "/api/admin/users/:userId/deactivate"},
		{Method: http.MethodDelete, Path: "/api/admin/users/:userId"},
	})
}

func TestAllAdminRoutesNoConflict(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	adminRouter := r.Group("/api/admin")

	assert.NotPanics(t, func() {
		admin.SetupAdminAnalysisRoutes(adminRouter,
			&analysis.AdminAnalysisHandler{}, middlewares.PlatformStatusConfig{})
		admin.SetupAdminAuditRoutes(adminRouter, &audit.AdminAuditHandler{})
		admin.SetupAdminCountryRoutes(adminRouter, &country.AdminCountryHandler{})
		admin.SetupAdminElapsedTimeRoutes(adminRouter,
			&elapsedtime.AdminElapsedTimeHandler{})
		admin.SetupAdminEmailRoutes(adminRouter, &email.AdminEmailHandler{})
		admin.SetupAdminHealthServiceRoutes(adminRouter,
			&healthservice.AdminHealthServiceHandler{})
		admin.SetupAdminLaboratoryRoutes(adminRouter,
			&laboratory.AdminLaboratoryHandler{})
		admin.SetupAdminMetricsRoutes(adminRouter, &metrics.AdminMetricsHandler{})
		admin.SetupAdminMicroorganismRoutes(adminRouter,
			&microorganism.AdminMicroorganismHandler{})
		admin.SetupAdminOriginRoutes(adminRouter, &origin.AdminOriginHandler{})
		admin.SetupAdminSampleRoutes(adminRouter, &sample.SampleHandler{})
		admin.SetupAdminSampleSourceRoutes(adminRouter,
			&samplesource.AdminSampleSourceHandler{})
		admin.SetupAdminSequencerRoutes(adminRouter,
			&sequencer.AdminSequencerHandler{})
		admin.SetupAdminTicketRoutes(adminRouter, &ticket.AdminTicketHandler{})
		admin.SetupAdminUserRoutes(adminRouter, &user.AdminUserHandler{})
	})

	assert.Len(t, r.Routes(), 87)
}
