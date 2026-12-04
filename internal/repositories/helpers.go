package repositories

import (
	"encoding/json"

	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

func nullUUID(id uuid.UUID) uuid.NullUUID {
	return uuid.NullUUID{UUID: id, Valid: id != uuid.Nil}
}

func nullText(s string) pgtype.Text {
	return pgtype.Text{String: s, Valid: s != ""}
}

func toJSON(m map[string]string) (json.RawMessage, error) {
	if m == nil {
		m = map[string]string{}
	}

	return json.Marshal(m)
}

func fromJSON(raw []byte) (models.JSONMap, error) {
	result := models.JSONMap{}
	if len(raw) == 0 {
		return result, nil
	}

	if err := json.Unmarshal(raw, &result); err != nil {
		return nil, err
	}

	return result, nil
}
