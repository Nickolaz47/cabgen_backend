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

func nullTextPtr(s *string) pgtype.Text {
	if s == nil {
		return pgtype.Text{Valid: false}
	}

	return pgtype.Text{String: *s, Valid: true}
}

func textToPtr(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}

	s := t.String
	return &s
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

func toDomainSlice[In, Out any](items []In, fn func(In) Out) []Out {
	result := make([]Out, len(items))
	for i, item := range items {
		result[i] = fn(item)
	}

	return result
}

func toDomainSliceErr[In, Out any](items []In, fn func(In) (Out, error)) (
	[]Out, error) {
	result := make([]Out, len(items))
	for i, item := range items {
		out, err := fn(item)
		if err != nil {
			return nil, err
		}
		result[i] = out
	}

	return result, nil
}
