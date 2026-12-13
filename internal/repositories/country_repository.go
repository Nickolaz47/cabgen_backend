package repositories

import (
	"context"

	"github.com/CABGenOrg/cabgen_backend/internal/db"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/sqlc"
)

type CountryRepository struct {
	DB db.Database
}

func NewCountryRepo(db db.Database) *CountryRepository {
	return &CountryRepository{DB: db}
}

func (r *CountryRepository) toDomain(sqlcModel sqlc.Country) (models.Country, error) {
	names, err := fromJSON(sqlcModel.Names)
	if err != nil {
		return models.Country{}, err
	}

	return models.Country{
		ID:    uint(sqlcModel.ID),
		Code:  sqlcModel.Code,
		Names: names,
	}, nil
}

func (r *CountryRepository) GetCountries(ctx context.Context) (
	[]models.Country, error) {
	queries := r.DB.Queries()

	sqlcCountries, err := queries.GetCountries(ctx)
	if err != nil {
		return nil, err
	}

	return toDomainSliceErr(sqlcCountries, r.toDomain)
}

func (r *CountryRepository) GetCountryByID(ctx context.Context, ID uint) (
	*models.Country, error) {
	queries := r.DB.Queries()

	sqlcCountry, err := queries.GetCountryByID(ctx, int64(ID))
	if err != nil {
		return nil, mapErrNotFound(err)
	}

	country, err := r.toDomain(sqlcCountry)
	if err != nil {
		return nil, err
	}

	return &country, nil
}

func (r *CountryRepository) GetCountryByCode(ctx context.Context, code string) (
	*models.Country, error) {
	queries := r.DB.Queries()

	sqlcCountry, err := queries.GetCountryByCode(ctx, code)
	if err != nil {
		return nil, mapErrNotFound(err)
	}

	country, err := r.toDomain(sqlcCountry)
	if err != nil {
		return nil, err
	}

	return &country, nil
}

func (r *CountryRepository) GetCountriesByName(ctx context.Context,
	name, lang string) ([]models.Country, error) {
	queries := r.DB.Queries()

	sqlcCountries, err := queries.GetCountriesByName(ctx,
		sqlc.GetCountriesByNameParams{Lang: lang, Name: name})
	if err != nil {
		return nil, err
	}

	return toDomainSliceErr(sqlcCountries, r.toDomain)
}

func (r *CountryRepository) GetCountryDuplicate(ctx context.Context,
	names models.JSONMap, code string) (*models.Country, error) {
	queries := r.DB.Queries()

	rawNames, err := toJSON(names)
	if err != nil {
		return nil, err
	}

	sqlcCountry, err := queries.GetCountryDuplicate(ctx,
		sqlc.GetCountryDuplicateParams{
			ExcludeCode: nullText(code),
			Names:       rawNames,
		})
	if err != nil {
		return nil, mapErrNotFound(err)
	}

	country, err := r.toDomain(sqlcCountry)
	if err != nil {
		return nil, err
	}

	return &country, nil
}

func (r *CountryRepository) CreateCountry(ctx context.Context,
	country *models.Country) error {
	queries := r.DB.Queries()

	rawNames, err := toJSON(country.Names)
	if err != nil {
		return err
	}

	created, err := queries.CreateCountry(ctx, sqlc.CreateCountryParams{
		Code:  country.Code,
		Names: rawNames,
	})
	if err != nil {
		return err
	}

	country.ID = uint(created.ID)

	return nil
}

func (r *CountryRepository) UpdateCountry(ctx context.Context,
	country *models.Country) error {
	queries := r.DB.Queries()

	rawNames, err := toJSON(country.Names)
	if err != nil {
		return err
	}

	_, err = queries.UpdateCountry(ctx, sqlc.UpdateCountryParams{
		ID:    int64(country.ID),
		Code:  country.Code,
		Names: rawNames,
	})

	return mapErrNotFound(err)
}

func (r *CountryRepository) DeleteCountry(ctx context.Context,
	country *models.Country) error {
	queries := r.DB.Queries()

	rows, err := queries.DeleteCountry(ctx, int64(country.ID))

	return mapExecRows(rows, err)
}
