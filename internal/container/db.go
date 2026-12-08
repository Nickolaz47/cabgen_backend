package container

import (
	"context"

	"github.com/CABGenOrg/cabgen_backend/internal/db"
)

func SetupDatabase(ctx context.Context, driver, dsn string) (db.Database, error) {
	return db.NewDatabase(ctx, driver, dsn)
}
