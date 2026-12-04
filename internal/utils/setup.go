package utils

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/CABGenOrg/cabgen_backend/internal/config"
	"github.com/CABGenOrg/cabgen_backend/internal/db"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/repositories"
	"github.com/CABGenOrg/cabgen_backend/internal/security"
)

func createAdminUser(ctx context.Context, database db.Database) error {
	gormDB := database.DB()
	hasher := security.NewPasswordHasher()

	var adminCount int64
	if err := gormDB.WithContext(ctx).Model(&models.User{}).
		Where("user_role = ?", models.Admin).Count(&adminCount).Error; err != nil {
		return fmt.Errorf("cannot check for existing admin: %w", err)
	}
	if adminCount > 0 {
		return nil
	}

	adminPassword := config.AdminPassword
	if adminPassword == "" {
		return errors.New("admin password is empty")
	}

	hashedPassword, err := hasher.Hash(adminPassword)
	if err != nil {
		return err
	}

	countryRepo := repositories.NewCountryRepo(database)
	country, err := countryRepo.GetCountryByCode(ctx, "BRA")
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return errors.New("BRA country not found, did you run the country seed?")
		}
		return fmt.Errorf("cannot fetch country BRA: %w", err)
	}

	adminToCreate := models.User{
		Name:      "Cabgen Admin",
		Username:  "admin",
		Email:     "admin@mail.com",
		Password:  hashedPassword,
		CountryID: country.ID,
		IsActive:  true,
		UserRole:  models.Admin,
		CreatedBy: "admin",
	}

	if err := gormDB.WithContext(ctx).Create(&adminToCreate).Error; err != nil {
		return fmt.Errorf("cannot create admin user: %v", err)
	}

	return nil
}

type bulkSeeder[T any] interface {
	Count(ctx context.Context) (int64, error)
	BulkInsert(ctx context.Context, items []T) error
}

func seedFromJSON[T any](ctx context.Context, name string,
	repo bulkSeeder[T], file string) error {
	count, err := repo.Count(ctx)
	if err != nil {
		return fmt.Errorf("cannot access seed table: %w", err)
	}
	if count > 0 {
		log.Printf("%s table already populated, skipping seed", name)
		return nil
	}

	if _, err := os.Stat(file); os.IsNotExist(err) {
		log.Printf("seed file not found, skipping: %s", file)
		return nil
	}

	items, err := LoadJSONFile[T](file)
	if err != nil {
		return err
	}

	if err := repo.BulkInsert(ctx, items); err != nil {
		return err
	}

	log.Printf("seeded %d %s from %s", len(items), name, file)
	return nil
}

type healthServiceSeed struct {
	Name         string  `json:"name"`
	Type         string  `json:"type"`
	CountryCode  string  `json:"country_code"`
	City         *string `json:"city"`
	Contactant   *string `json:"contactant"`
	ContactEmail *string `json:"contact_email"`
	ContactPhone *string `json:"contact_phone"`
	IsActive     bool    `json:"is_active"`
}

func seedHealthServices(ctx context.Context, database db.Database,
	file string) error {
	repo := repositories.NewHealthServiceSeedRepository(database.DB())
	count, err := repo.Count(ctx)
	if err != nil {
		return fmt.Errorf("cannot access health_services table: %w", err)
	}
	if count > 0 {
		log.Printf("health_services table already populated, skipping seed")
		return nil
	}

	if _, err := os.Stat(file); os.IsNotExist(err) {
		log.Printf("seed file not found, skipping: %s", file)
		return nil
	}

	seeds, err := LoadJSONFile[healthServiceSeed](file)
	if err != nil {
		return err
	}

	countryRepo := repositories.NewCountryRepo(database)
	healthServices := make([]models.HealthService, len(seeds))
	for i, seed := range seeds {
		country, err := countryRepo.GetCountryByCode(ctx, seed.CountryCode)
		if err != nil {
			return fmt.Errorf("cannot resolve country %s for health service %s: %w",
				seed.CountryCode, seed.Name, err)
		}

		healthServices[i] = models.HealthService{
			Name:         seed.Name,
			Type:         models.HealthServiceType(seed.Type),
			CountryID:    country.ID,
			City:         seed.City,
			Contactant:   seed.Contactant,
			ContactEmail: seed.ContactEmail,
			ContactPhone: seed.ContactPhone,
			IsActive:     seed.IsActive,
		}
	}

	if err := repo.BulkInsert(ctx, healthServices); err != nil {
		return err
	}

	log.Printf("seeded %d health_services from %s", len(healthServices), file)
	return nil
}

func Setup(database db.Database) error {
	ctx := context.Background()

	rootDir, err := GetProjectRoot()
	if err != nil {
		return err
	}

	countriesJSON := filepath.Join(rootDir, "jsons/countries.json")
	if err := seedFromJSON(ctx, "countries",
		repositories.NewCountrySeedRepository(database), countriesJSON); err != nil {
		return err
	}

	microJSON := filepath.Join(rootDir, "jsons/microorganisms.json")
	if err := seedFromJSON(ctx, "microorganisms",
		repositories.NewMicroorganismSeedRepository(database),
		microJSON); err != nil {
		return err
	}

	originsJSON := filepath.Join(rootDir, "jsons/origins.json")
	if err := seedFromJSON(ctx, "origins",
		repositories.NewOriginSeedRepository(database),
		originsJSON); err != nil {
		return err
	}

	sequencersJSON := filepath.Join(rootDir, "jsons/sequencers.json")
	if err := seedFromJSON(ctx, "sequencers",
		repositories.NewSequencerSeedRepository(database),
		sequencersJSON); err != nil {
		return err
	}

	laboratoriesJSON := filepath.Join(rootDir, "jsons/laboratories.json")
	if err := seedFromJSON(ctx, "laboratories",
		repositories.NewLaboratorySeedRepository(database),
		laboratoriesJSON); err != nil {
		return err
	}

	sampleSourcesJSON := filepath.Join(rootDir, "jsons/sample_sources.json")
	if err := seedFromJSON(ctx, "sample_sources",
		repositories.NewSampleSourceSeedRepository(database),
		sampleSourcesJSON); err != nil {
		return err
	}

	healthServicesJSON := filepath.Join(rootDir, "jsons/health_services.json")
	if err := seedHealthServices(ctx, database, healthServicesJSON); err != nil {
		return err
	}

	if err := createAdminUser(ctx, database); err != nil {
		return err
	}

	return nil
}
