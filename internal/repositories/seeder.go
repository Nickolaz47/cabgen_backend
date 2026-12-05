package repositories

import (
	"context"
	"encoding/json"

	"github.com/CABGenOrg/cabgen_backend/internal/db"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/sqlc"
)

type CountrySeedRepository struct {
	DB db.Database
}

func NewCountrySeedRepository(db db.Database) *CountrySeedRepository {
	return &CountrySeedRepository{DB: db}
}

func (r *CountrySeedRepository) BulkInsert(ctx context.Context,
	countries []models.Country) error {
	q := r.DB.Queries()

	for _, country := range countries {
		names, err := toJSON(country.Names)
		if err != nil {
			return err
		}

		if _, err := q.CreateCountry(ctx, sqlc.CreateCountryParams{
			Code:  country.Code,
			Names: names,
		}); err != nil {
			return err
		}
	}

	return nil
}

func (r *CountrySeedRepository) Count(ctx context.Context) (int64, error) {
	return r.DB.Queries().CountCountries(ctx)
}

type MicroorganismSeedRepository struct {
	DB db.Database
}

func NewMicroorganismSeedRepository(db db.Database) *MicroorganismSeedRepository {
	return &MicroorganismSeedRepository{DB: db}
}

func (r *MicroorganismSeedRepository) BulkInsert(ctx context.Context,
	microorganisms []models.Microorganism) error {
	q := r.DB.Queries()

	for _, micro := range microorganisms {
		variety, err := toJSON(micro.Variety)
		if err != nil {
			return err
		}

		if _, err := q.CreateMicroorganism(ctx, sqlc.CreateMicroorganismParams{
			Taxon:    string(micro.Taxon),
			Species:  micro.Species,
			Variety:  variety,
			IsActive: micro.IsActive,
		}); err != nil {
			return err
		}
	}

	return nil
}

func (r *MicroorganismSeedRepository) Count(ctx context.Context) (int64, error) {
	return r.DB.Queries().CountMicroorganisms(ctx)
}

type OriginSeedRepository struct {
	DB db.Database
}

func NewOriginSeedRepository(db db.Database) *OriginSeedRepository {
	return &OriginSeedRepository{DB: db}
}

func (r *OriginSeedRepository) BulkInsert(ctx context.Context,
	origins []models.Origin) error {
	q := r.DB.Queries()

	for _, origin := range origins {
		names, err := json.Marshal(origin.Names)
		if err != nil {
			return err
		}

		if _, err := q.CreateOrigin(ctx, sqlc.CreateOriginParams{
			Names:    names,
			IsActive: origin.IsActive,
		}); err != nil {
			return err
		}
	}

	return nil
}

func (r *OriginSeedRepository) Count(ctx context.Context) (int64, error) {
	return r.DB.Queries().CountOrigins(ctx)
}

type SequencerSeedRepository struct {
	DB db.Database
}

func NewSequencerSeedRepository(db db.Database) *SequencerSeedRepository {
	return &SequencerSeedRepository{DB: db}
}

func (r *SequencerSeedRepository) BulkInsert(ctx context.Context,
	sequencers []models.Sequencer) error {
	q := r.DB.Queries()

	for _, seq := range sequencers {
		if _, err := q.CreateSequencer(ctx, sqlc.CreateSequencerParams{
			Brand:    seq.Brand,
			Model:    seq.Model,
			IsActive: seq.IsActive,
		}); err != nil {
			return err
		}
	}

	return nil
}

func (r *SequencerSeedRepository) Count(ctx context.Context) (int64, error) {
	return r.DB.Queries().CountSequencers(ctx)
}

type LaboratorySeedRepository struct {
	DB db.Database
}

func NewLaboratorySeedRepository(db db.Database) *LaboratorySeedRepository {
	return &LaboratorySeedRepository{DB: db}
}

func (r *LaboratorySeedRepository) BulkInsert(ctx context.Context,
	laboratories []models.Laboratory) error {
	q := r.DB.Queries()

	for _, lab := range laboratories {
		if _, err := q.CreateLaboratory(ctx, sqlc.CreateLaboratoryParams{
			Name:         lab.Name,
			Abbreviation: lab.Abbreviation,
			IsActive:     lab.IsActive,
		}); err != nil {
			return err
		}
	}

	return nil
}

func (r *LaboratorySeedRepository) Count(ctx context.Context) (int64, error) {
	return r.DB.Queries().CountLaboratories(ctx)
}

type SampleSourceSeedRepository struct {
	DB db.Database
}

func NewSampleSourceSeedRepository(db db.Database) *SampleSourceSeedRepository {
	return &SampleSourceSeedRepository{DB: db}
}

func (r *SampleSourceSeedRepository) BulkInsert(ctx context.Context,
	sampleSources []models.SampleSource) error {
	q := r.DB.Queries()

	for _, source := range sampleSources {
		names, err := toJSON(source.Names)
		if err != nil {
			return err
		}

		groups, err := toJSON(source.Groups)
		if err != nil {
			return err
		}

		if _, err := q.CreateSampleSource(ctx, sqlc.CreateSampleSourceParams{
			Names:    names,
			Groups:   groups,
			IsActive: source.IsActive,
		}); err != nil {
			return err
		}
	}

	return nil
}

func (r *SampleSourceSeedRepository) Count(ctx context.Context) (int64, error) {
	return r.DB.Queries().CountSampleSources(ctx)
}

type HealthServiceSeedRepository struct {
	DB db.Database
}

func NewHealthServiceSeedRepository(db db.Database) *HealthServiceSeedRepository {
	return &HealthServiceSeedRepository{DB: db}
}

func (r *HealthServiceSeedRepository) BulkInsert(ctx context.Context,
	healthServices []models.HealthService) error {
	q := r.DB.Queries()

	for _, hs := range healthServices {
		if _, err := q.CreateHealthService(ctx, sqlc.CreateHealthServiceParams{
			Name:         hs.Name,
			Type:         string(hs.Type),
			CountryID:    int64(hs.CountryID),
			City:         nullTextPtr(hs.City),
			Contactant:   nullTextPtr(hs.Contactant),
			ContactEmail: nullTextPtr(hs.ContactEmail),
			ContactPhone: nullTextPtr(hs.ContactPhone),
			IsActive:     hs.IsActive,
		}); err != nil {
			return err
		}
	}

	return nil
}

func (r *HealthServiceSeedRepository) Count(ctx context.Context) (int64, error) {
	return r.DB.Queries().CountHealthServices(ctx)
}
