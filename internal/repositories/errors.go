package repositories

import (
	"errors"

	"github.com/jackc/pgx/v5"
)

// ErrNotFound indica que a query :one não encontrou nenhuma linha.
var ErrNotFound = errors.New("record not found")

func mapErrNotFound(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}

	return err
}
