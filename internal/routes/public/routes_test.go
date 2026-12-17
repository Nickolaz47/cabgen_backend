package public_test

import (
	"net/http"
	"testing"

	"github.com/CABGenOrg/cabgen_backend/internal/handlers/public/auth"
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/public/contact"
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/public/country"
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/public/health"
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/public/metrics"
	"github.com/CABGenOrg/cabgen_backend/internal/routes/public"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestSetupPublicAuthRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	assert.NotPanics(t, func() {
		public.SetupPublicAuthRoutes(r.Group("/api"), &auth.AuthHandler{})
	})

	testutils.AssertRoutes(t, r, []testutils.ExpectedRoute{
		{Method: http.MethodPost, Path: "/api/auth/register"},        // rate limit: 3/min
		{Method: http.MethodPost, Path: "/api/auth/login"},           // rate limit: 5/min
		{Method: http.MethodPost, Path: "/api/auth/refresh"},         // uses refresh_token cookie
		{Method: http.MethodPost, Path: "/api/auth/forgot-password"}, // rate limit: 3/min
		{Method: http.MethodPost, Path: "/api/auth/reset-password"},  // rate limit: 3/min
		{Method: http.MethodPost, Path: "/api/auth/logout"},
	})
}

func TestSetupContactRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	assert.NotPanics(t, func() {
		public.SetupContactRoutes(r.Group("/api"), &contact.TicketHandler{})
	})

	testutils.AssertRoutes(t, r, []testutils.ExpectedRoute{
		{Method: http.MethodPost, Path: "/api/contact"},                         // rate limit: 5/min
		{Method: http.MethodGet, Path: "/api/contact/tickets/:token"},           // rate limit: 30/min
		{Method: http.MethodPost, Path: "/api/contact/tickets/:token/messages"}, // rate limit: 5/min
	})
}

func TestSetupCountryRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	assert.NotPanics(t, func() {
		public.SetupCountryRoutes(r.Group("/api"), &country.PublicCountryHandler{})
	})

	testutils.AssertRoutes(t, r, []testutils.ExpectedRoute{
		{Method: http.MethodGet, Path: "/api/countries"},
	})
}

func TestSetupHealthRoute(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	assert.NotPanics(t, func() {
		public.SetupHealthRoute(r.Group("/api"), &health.HealthHandler{})
	})

	testutils.AssertRoutes(t, r, []testutils.ExpectedRoute{
		{Method: http.MethodGet, Path: "/api/health"},
	})
}

func TestSetupMetricsRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	assert.NotPanics(t, func() {
		public.SetupMetricsRoutes(r.Group("/api"), &metrics.MetricsHandler{})
	})

	testutils.AssertRoutes(t, r, []testutils.ExpectedRoute{
		{Method: http.MethodGet, Path: "/api/metrics"},
	})
}

func TestAllPublicRoutesNoConflict(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	api := r.Group("/api")

	assert.NotPanics(t, func() {
		public.SetupPublicAuthRoutes(api, &auth.AuthHandler{})
		public.SetupContactRoutes(api, &contact.TicketHandler{})
		public.SetupCountryRoutes(api, &country.PublicCountryHandler{})
		public.SetupHealthRoute(api, &health.HealthHandler{})
		public.SetupMetricsRoutes(api, &metrics.MetricsHandler{})
	})

	assert.Len(t, r.Routes(), 12)
}
