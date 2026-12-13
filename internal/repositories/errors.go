package repositories

import (
	"errors"

	"github.com/CABGenOrg/cabgen_backend/internal/apperrors"
	"github.com/jackc/pgx/v5"
)

func mapErrNotFound(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return apperrors.ErrNotFound
	}

	return err
}

func mapExecRows(rows int64, err error) error {
	if err != nil {
		return err
	}

	if rows == 0 {
		return apperrors.ErrNotFound
	}

	return nil
}
