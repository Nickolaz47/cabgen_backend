package common_test

import (
	"net/http"
	"testing"

	"github.com/CABGenOrg/cabgen_backend/internal/handlers/common/analysis"
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/common/auth"
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/common/city"
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/common/metrics"
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/common/sample"
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/common/selectoptions"
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/common/user"
	"github.com/CABGenOrg/cabgen_backend/internal/middlewares"
	"github.com/CABGenOrg/cabgen_backend/internal/routes/common"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestSetupAnalysisRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	assert.NotPanics(t, func() {
		common.SetupAnalysisRoutes(r.Group("/api"),
			&analysis.AnalysisHandler{}, middlewares.PlatformStatusConfig{})
	})

	// Group middleware: middlewares.AnalysisDisabledMiddleware
	testutils.AssertRoutes(t, r, []testutils.ExpectedRoute{
		{Method: http.MethodGet, Path: "/api/analyses"},                           // query: ?page=&originCode=&type=
		{Method: http.MethodGet, Path: "/api/analyses/:analysisId"},               // path: analysisId (UUID)
		{Method: http.MethodGet, Path: "/api/analyses/:analysisId/:fastqcReport"}, // path: fastqcReport (read1|read2)
		{Method: http.MethodGet, Path: "/api/analyses/:analysisId/download/zip"},
		{Method: http.MethodPost, Path: "/api/analyses"},
		{Method: http.MethodPost, Path: "/api/analyses/batch"},
		{Method: http.MethodPost, Path: "/api/analyses/download/tsv"},
		{Method: http.MethodDelete, Path: "/api/analyses/:analysisId"},
	})
}

func TestSetupCommonAuthRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	assert.NotPanics(t, func() {
		common.SetupCommonAuthRoutes(r.Group("/api"), &auth.AuthHandler{})
	})

	testutils.AssertRoutes(t, r, []testutils.ExpectedRoute{
		{Method: http.MethodGet, Path: "/api/auth/me"},
	})
}

func TestSetupCityRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	assert.NotPanics(t, func() {
		common.SetupCityRoutes(r.Group("/api"), &city.CityHandler{})
	})

	testutils.AssertRoutes(t, r, []testutils.ExpectedRoute{
		{Method: http.MethodGet, Path: "/api/cities"},
	})
}

func TestSetupUserMetricsRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	assert.NotPanics(t, func() {
		common.SetupUserMetricsRoutes(r.Group("/api"), &metrics.MetricsHandler{})
	})

	testutils.AssertRoutes(t, r, []testutils.ExpectedRoute{
		{Method: http.MethodGet, Path: "/api/users/me/metrics"},
	})
}

func TestSetupSampleRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	assert.NotPanics(t, func() {
		common.SetupSampleRoutes(r.Group("/api"), &sample.SampleHandler{})
	})

	testutils.AssertRoutes(t, r, []testutils.ExpectedRoute{
		{Method: http.MethodGet, Path: "/api/samples"}, // query: ?page=&input=
		{Method: http.MethodGet, Path: "/api/samples/:sampleId"},
		{Method: http.MethodPost, Path: "/api/samples"},
		{Method: http.MethodPut, Path: "/api/samples/:sampleId/upload"},
		{Method: http.MethodPut, Path: "/api/samples/:sampleId"},
		{Method: http.MethodDelete, Path: "/api/samples/:sampleId"},
		{Method: http.MethodGet, Path: "/api/samples/download/template"},
		{Method: http.MethodPost, Path: "/api/samples/table"},
	})
}

func TestSetupSelectOptionRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	assert.NotPanics(t, func() {
		common.SetupSelectOptionRoutes(r.Group("/api"),
			&selectoptions.SelectOptionsHandler{})
	})

	testutils.AssertRoutes(t, r, []testutils.ExpectedRoute{
		{Method: http.MethodGet, Path: "/api/select-options/enum"},
		{Method: http.MethodGet, Path: "/api/select-options/form"},
	})
}

func TestSetupUserRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	assert.NotPanics(t, func() {
		common.SetupUserRoutes(r.Group("/api"), &user.UserHandler{})
	})

	testutils.AssertRoutes(t, r, []testutils.ExpectedRoute{
		{Method: http.MethodGet, Path: "/api/users/me"},
		{Method: http.MethodPut, Path: "/api/users/me"},
		{Method: http.MethodDelete, Path: "/api/users/me"},
		{Method: http.MethodPost, Path: "/api/users/me/update-password"},
		{Method: http.MethodPost, Path: "/api/users/me/request-email-update"},
		{Method: http.MethodPost, Path: "/api/users/me/confirm-email-update"},
	})
}

func TestAllCommonRoutesNoConflict(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	api := r.Group("/api")

	assert.NotPanics(t, func() {
		common.SetupAnalysisRoutes(api, &analysis.AnalysisHandler{},
			middlewares.PlatformStatusConfig{})
		common.SetupCommonAuthRoutes(api, &auth.AuthHandler{})
		common.SetupCityRoutes(api, &city.CityHandler{})
		common.SetupUserMetricsRoutes(api, &metrics.MetricsHandler{})
		common.SetupSampleRoutes(api, &sample.SampleHandler{})
		common.SetupSelectOptionRoutes(api, &selectoptions.SelectOptionsHandler{})
		common.SetupUserRoutes(api, &user.UserHandler{})
	})

	assert.Len(t, r.Routes(), 27)
}
