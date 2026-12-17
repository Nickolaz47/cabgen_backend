package testutils

import (
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

type ExpectedRoute struct {
	Method string
	Path   string
}

func AssertRoutes(t *testing.T, r *gin.Engine, expected []ExpectedRoute) {
	t.Helper()

	actual := r.Routes()
	assert.Len(t, actual, len(expected))

	seen := make(map[ExpectedRoute]struct{}, len(actual))
	for _, route := range actual {
		seen[ExpectedRoute{Method: route.Method, Path: route.Path}] = struct{}{}
	}

	for _, exp := range expected {
		_, ok := seen[exp]
		assert.True(t, ok, "missing route: %s %s", exp.Method, exp.Path)
	}
}
