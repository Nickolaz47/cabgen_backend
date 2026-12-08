package repositories_test

import (
	"context"
	"log"
	"os"
	"testing"

	"github.com/CABGenOrg/cabgen_backend/internal/db"
	"github.com/CABGenOrg/cabgen_backend/internal/testutils"
)

var testPG *testutils.PostgresTestServer

func TestMain(m *testing.M) {
	os.Exit(runTests(m))
}

func runTests(m *testing.M) int {
	ctx := context.Background()

	var err error
	testPG, err = testutils.NewPostgresTestServer(ctx, "../migrations")
	if err != nil {
		log.Fatalf("failed to start postgres test server: %v", err)
	}
	defer testPG.Close()

	return m.Run()
}

func newTestDB(t *testing.T) db.Database {
	t.Helper()
	return testPG.NewDatabase(t)
}
