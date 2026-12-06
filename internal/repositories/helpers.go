package repositories

import (
	"encoding/json"
	"time"

	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

func nullUUID(id uuid.UUID) uuid.NullUUID {
	return uuid.NullUUID{UUID: id, Valid: id != uuid.Nil}
}

func nullUUIDPtr(id *uuid.UUID) uuid.NullUUID {
	if id == nil {
		return uuid.NullUUID{Valid: false}
	}

	return uuid.NullUUID{UUID: *id, Valid: *id != uuid.Nil}
}

func uuidToPtr(id uuid.NullUUID) *uuid.UUID {
	if !id.Valid {
		return nil
	}

	v := id.UUID
	return &v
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

func nullBoolPtr(b *bool) pgtype.Bool {
	if b == nil {
		return pgtype.Bool{Valid: false}
	}

	return pgtype.Bool{Bool: *b, Valid: true}
}

func nullInt4(n int) pgtype.Int4 {
	if n <= 0 {
		return pgtype.Int4{Valid: false}
	}

	return pgtype.Int4{Int32: int32(n), Valid: true}
}

func nullTimestamptzPtr(t *time.Time) pgtype.Timestamptz {
	if t == nil {
		return pgtype.Timestamptz{Valid: false}
	}

	return pgtype.Timestamptz{Time: *t, Valid: true}
}

func timestamptzToPtr(t pgtype.Timestamptz) *time.Time {
	if !t.Valid {
		return nil
	}

	ts := t.Time
	return &ts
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
