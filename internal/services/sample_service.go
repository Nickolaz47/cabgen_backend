package services

import (
	"context"
	"errors"
	"os"
	"path/filepath"

	"github.com/CABGenOrg/cabgen_backend/internal/apperrors"
	"github.com/CABGenOrg/cabgen_backend/internal/logging"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/validations"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type SampleRepository interface {
	GetSamples(ctx context.Context, input string,
		userID uuid.UUID, limit, offset int) ([]models.Sample, int64,
		error)
	GetSampleByID(ctx context.Context, ID uuid.UUID) (*models.Sample, error)
	CreateSample(ctx context.Context, sample *models.Sample) error
	CreateSamples(ctx context.Context, samples []models.Sample) error
	UpdateSample(ctx context.Context, sample *models.Sample) error
	DeleteSample(ctx context.Context, sample *models.Sample) error
}

type SampleService interface {
	PrepareSampleFolder(ctx context.Context, userID,
		sampleID uuid.UUID) (string, error)
	GetSampleForUpload(ctx context.Context,
		sampleID uuid.UUID) (*models.Sample, error)
	FindAll(ctx context.Context, input string, userID uuid.UUID,
		offset int, language string) ([]models.SampleResponse, int, error)
	FindByID(ctx context.Context, sampleID, userID uuid.UUID,
		language string) (*models.SampleResponse, error)
	Create(ctx context.Context, input models.SampleCreateDTO,
		language string) (*models.SampleResponse, error)
	CreateMany(ctx context.Context,
		inputs []models.SampleCreateDTO) (int, error)
	AttachFiles(ctx context.Context, sampleID, userID uuid.UUID,
		input models.SampleAttachmentInput) error
	Update(ctx context.Context, sampleID, userID uuid.UUID,
		input models.SampleUpdateDTO,
		language string) (*models.SampleResponse, error)
	Delete(ctx context.Context, sampleID, userID uuid.UUID) error
}

type sampleService struct {
	Repo              SampleRepository
	CountryRepo       CountryRepository
	UserRepo          UserRepository
	OriginRepo        OriginRepository
	SampleSourceRepo  SampleSourceRepository
	MicroorganismRepo MicroorganismRepository
	SequencerRepo     SequencerRepository
	LaboratoryRepo    LaboratoryRepository
	HealthServiceRepo HealthServiceRepository
	RootDir           string
	Logger            *zap.Logger
}

func NewSampleService(
	repo SampleRepository,
	countryRepo CountryRepository,
	userRepo UserRepository,
	originRepo OriginRepository,
	sampleSourceRepo SampleSourceRepository,
	microorganismRepo MicroorganismRepository,
	sequencerRepo SequencerRepository,
	laboratoryRepo LaboratoryRepository,
	healthServiceRepo HealthServiceRepository,
	rootDir string,
	logger *zap.Logger) SampleService {
	return &sampleService{
		Repo:              repo,
		CountryRepo:       countryRepo,
		UserRepo:          userRepo,
		OriginRepo:        originRepo,
		SampleSourceRepo:  sampleSourceRepo,
		MicroorganismRepo: microorganismRepo,
		SequencerRepo:     sequencerRepo,
		LaboratoryRepo:    laboratoryRepo,
		HealthServiceRepo: healthServiceRepo,
		RootDir:           rootDir,
		Logger:            logger,
	}
}

func (s *sampleService) getSampleFolderPath(userID, sampleID uuid.UUID) string {
	return filepath.Join(
		s.RootDir,
		"uploads",
		"users", userID.String(),
		"samples", sampleID.String(),
	)
}

func (s *sampleService) PrepareSampleFolder(ctx context.Context,
	userID, sampleID uuid.UUID) (string, error) {
	basePath := s.getSampleFolderPath(userID, sampleID)

	if err := os.MkdirAll(basePath, 0755); err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"SampleService", "PrepareSampleFolder",
			logging.CreateFolderError, err,
			zap.String("sample_id", sampleID.String()),
		)...)
		return "", apperrors.ErrCreateFolder
	}

	return basePath, nil
}

func (s *sampleService) GetSampleForUpload(ctx context.Context,
	sampleID uuid.UUID) (*models.Sample, error) {
	sample, err := s.Repo.GetSampleByID(ctx, sampleID)
	if errors.Is(err, apperrors.ErrNotFound) {
		return nil, apperrors.ErrNotFound
	}
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"SampleService", "GetSampleForUpload",
			logging.DatabaseError, err,
			zap.String("sample_id", sampleID.String()),
		)...)
		return nil, apperrors.ErrInternal
	}
	return sample, nil
}

func (s *sampleService) FindAll(ctx context.Context, input string,
	userID uuid.UUID, offset int, language string) (
	[]models.SampleResponse, int, error) {
	samples, total, err := s.Repo.GetSamples(ctx, input, userID,
		ListPageLimit, offset)
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"SampleService", "FindAll",
			logging.DatabaseError, err,
		)...)
		return nil, 0, apperrors.ErrInternal
	}

	responses := make([]models.SampleResponse, len(samples))
	for i, sample := range samples {
		responses[i] = sample.ToResponse(language)
	}

	return responses, TotalPages(total), nil
}

func (s *sampleService) FindByID(
	ctx context.Context, sampleID, userID uuid.UUID,
	language string) (*models.SampleResponse, error) {
	sample, err := s.Repo.GetSampleByID(ctx, sampleID)
	if errors.Is(err, apperrors.ErrNotFound) {
		s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
			"SampleService", "FindByID", logging.DatabaseNotFoundError, err,
			zap.String("sample_id", sampleID.String()),
		)...)
		return nil, apperrors.ErrNotFound
	}

	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"SampleService", "FindByID",
			logging.DatabaseError, err, zap.String("sample_id", sampleID.String()))...)
		return nil, apperrors.ErrInternal
	}

	if userID != uuid.Nil && userID != sample.UserID {
		s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
			"SampleService", "FindByID", logging.Unauthorized, err,
			zap.String("sample_id", sampleID.String()),
		)...)
		return nil, apperrors.ErrUnauthorized
	}

	response := sample.ToResponse(language)
	return &response, nil
}

func (s *sampleService) Create(
	ctx context.Context,
	input models.SampleCreateDTO,
	language string) (*models.SampleResponse, error) {
	sample, err := s.buildSample(ctx, input)
	if err != nil {
		return nil, err
	}

	if err := s.Repo.CreateSample(ctx, sample); err != nil {
		s.Logger.Error("Service Error",
			logging.ServiceLogging(ctx,
				"SampleService", "Create",
				logging.DatabaseError, err,
			)...)
		return nil, apperrors.ErrInternal
	}

	response := sample.ToResponse(language)
	return &response, nil
}

func (s *sampleService) buildSample(ctx context.Context,
	input models.SampleCreateDTO) (*models.Sample, error) {
	country, err := s.CountryRepo.GetCountryByCode(ctx, input.CountryCode)
	if err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			s.Logger.Error("Service Error",
				logging.ServiceLogging(ctx,
					"SampleService", "Create",
					logging.ExternalRepositoryNotFoundError, err,
				)...)
			return nil, apperrors.ErrInvalidCountryCode
		}
		s.Logger.Error("Service Error",
			logging.ServiceLogging(ctx,
				"SampleService", "Create",
				logging.ExternalRepositoryError, err,
			)...)
		return nil, apperrors.ErrInternal
	}

	user, err := s.UserRepo.GetUserByID(ctx, input.UserID)
	if err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			s.Logger.Error("Service Error",
				logging.ServiceLogging(ctx,
					"SampleService", "Create",
					logging.ExternalRepositoryNotFoundError, err,
				)...)
			return nil, apperrors.ErrUserNotFound
		}
		s.Logger.Error("Service Error",
			logging.ServiceLogging(ctx,
				"SampleService", "Create",
				logging.ExternalRepositoryError, err,
			)...)
		return nil, apperrors.ErrInternal
	}

	origin, err := s.OriginRepo.GetOriginByID(ctx, input.OriginID)
	if err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			s.Logger.Error("Service Error",
				logging.ServiceLogging(ctx,
					"SampleService", "Create",
					logging.ExternalRepositoryNotFoundError, err,
				)...)
			return nil, apperrors.ErrOriginNotFound
		}
		s.Logger.Error("Service Error",
			logging.ServiceLogging(ctx,
				"SampleService", "Create",
				logging.ExternalRepositoryError, err,
			)...)
		return nil, apperrors.ErrInternal
	}

	sampleSource, err := s.SampleSourceRepo.GetSampleSourceByID(ctx,
		input.SampleSourceID)
	if err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			s.Logger.Error("Service Error",
				logging.ServiceLogging(ctx,
					"SampleService", "Create",
					logging.ExternalRepositoryNotFoundError, err,
				)...)
			return nil, apperrors.ErrSampleSourceNotFound
		}
		s.Logger.Error("Service Error",
			logging.ServiceLogging(ctx,
				"SampleService", "Create",
				logging.ExternalRepositoryError, err,
			)...)
		return nil, apperrors.ErrInternal
	}

	microorganism, err := s.MicroorganismRepo.GetMicroorganismByID(ctx,
		input.MicroorganismID)
	if err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			s.Logger.Error("Service Error",
				logging.ServiceLogging(ctx,
					"SampleService", "Create",
					logging.ExternalRepositoryNotFoundError, err,
				)...)
			return nil, apperrors.ErrMicroorganismNotFound
		}
		s.Logger.Error("Service Error",
			logging.ServiceLogging(ctx,
				"SampleService", "Create",
				logging.ExternalRepositoryError, err,
			)...)
		return nil, apperrors.ErrInternal
	}

	sequencer, err := s.SequencerRepo.GetSequencerByID(ctx,
		input.SequencerID)
	if err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			s.Logger.Error("Service Error",
				logging.ServiceLogging(ctx,
					"SampleService", "Create",
					logging.ExternalRepositoryNotFoundError, err,
				)...)
			return nil, apperrors.ErrSequencerNotFound
		}
		s.Logger.Error("Service Error",
			logging.ServiceLogging(ctx,
				"SampleService", "Create",
				logging.ExternalRepositoryError, err,
			)...)
		return nil, apperrors.ErrInternal
	}

	laboratory, err := s.LaboratoryRepo.GetLaboratoryByID(ctx,
		input.LaboratoryID)
	if err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			s.Logger.Error("Service Error",
				logging.ServiceLogging(ctx,
					"SampleService", "Create",
					logging.ExternalRepositoryNotFoundError, err,
				)...)
			return nil, apperrors.ErrLaboratoryNotFound
		}
		s.Logger.Error("Service Error",
			logging.ServiceLogging(ctx,
				"SampleService", "Create",
				logging.ExternalRepositoryError, err,
			)...)
		return nil, apperrors.ErrInternal
	}

	healthService, err := s.HealthServiceRepo.GetHealthServiceByID(ctx,
		input.HealthServiceID)
	if err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			s.Logger.Error("Service Error",
				logging.ServiceLogging(ctx,
					"SampleService", "Create",
					logging.ExternalRepositoryNotFoundError, err,
				)...)
			return nil, apperrors.ErrHealthServiceNotFound
		}
		s.Logger.Error("Service Error",
			logging.ServiceLogging(ctx,
				"SampleService", "Create",
				logging.ExternalRepositoryError, err,
			)...)
		return nil, apperrors.ErrInternal
	}

	sample := models.Sample{
		OriginCode:      input.OriginCode,
		CollectionDate:  *models.ToTimePtr(&input.CollectionDate),
		RunNumber:       input.RunNumber,
		RunDate:         *models.ToTimePtr(&input.RunDate),
		City:            input.City,
		Gender:          input.Gender,
		DateOfBirth:     models.ToTimePtr(input.DateOfBirth),
		InNetwork:       *input.InNetwork,
		CountryID:       country.ID,
		UserID:          user.ID,
		OriginID:        origin.ID,
		SampleSourceID:  sampleSource.ID,
		MicroorganismID: microorganism.ID,
		SequencerID:     sequencer.ID,
		LaboratoryID:    laboratory.ID,
		HealthServiceID: healthService.ID,
	}

	sample.Country = *country
	sample.User = *user
	sample.Origin = *origin
	sample.SampleSource = *sampleSource
	sample.Microorganism = *microorganism
	sample.Sequencer = *sequencer
	sample.Laboratory = *laboratory
	sample.HealthService = *healthService

	return &sample, nil
}

func (s *sampleService) CreateMany(ctx context.Context,
	inputs []models.SampleCreateDTO) (int, error) {
	samples := make([]models.Sample, 0, len(inputs))
	for _, input := range inputs {
		sample, err := s.buildSample(ctx, input)
		if err != nil {
			return 0, err
		}

		samples = append(samples, *sample)
	}

	if err := s.Repo.CreateSamples(ctx, samples); err != nil {
		s.Logger.Error("Service Error",
			logging.ServiceLogging(ctx,
				"SampleService", "CreateMany",
				logging.DatabaseError, err,
			)...)
		return 0, apperrors.ErrInternal
	}

	return len(samples), nil
}

func (s *sampleService) AttachFiles(ctx context.Context,
	sampleID, userID uuid.UUID,
	input models.SampleAttachmentInput) error {
	sample, err := s.Repo.GetSampleByID(ctx, sampleID)
	if errors.Is(err, apperrors.ErrNotFound) {
		s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
			"SampleService", "AttachFiles", logging.DatabaseNotFoundError, err,
			zap.String("sample_id", sampleID.String()),
		)...)
		return apperrors.ErrNotFound
	}

	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"SampleService", "AttachFiles", logging.DatabaseError, err,
			zap.String("sample_id", sampleID.String()),
		)...)
		return apperrors.ErrInternal
	}

	if userID != uuid.Nil && userID != sample.UserID {
		s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
			"SampleService", "AttachFiles", logging.Unauthorized, err,
			zap.String("sample_id", sampleID.String()),
		)...)
		return apperrors.ErrUnauthorized
	}

	if input.Fastq1 == nil && input.Fastq2 == nil && input.Fasta == nil {
		return apperrors.ErrMissingFiles
	} else if input.Fastq1 != nil && input.Fastq2 == nil {
		return apperrors.ErrMissingFastq2
	} else if input.Fastq1 == nil && input.Fastq2 != nil {
		return apperrors.ErrMissingFastq1
	} else if input.Fastq1 != nil && input.Fastq2 != nil &&
		*input.Fastq1 == *input.Fastq2 {
		return apperrors.ErrDuplicateFastqFiles
	}

	oldFastq1 := sample.Fastq1
	oldFastq2 := sample.Fastq2
	oldFasta := sample.Fasta

	validations.ApplySampleFilesUpdate(sample, &input)

	if err := s.Repo.UpdateSample(ctx, sample); err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"SampleService", "AttachFiles",
			logging.DatabaseError, err,
			zap.String("sample_id", sampleID.String()),
		)...)
		return apperrors.ErrInternal
	}

	// Keep old filenames still referenced by an active field, and remove
	// shared obsolete files at most once.
	keep := make(map[string]struct{}, 3)
	for _, f := range []*string{sample.Fastq1, sample.Fastq2, sample.Fasta} {
		if f != nil {
			keep[*f] = struct{}{}
		}
	}

	sampleDir := s.getSampleFolderPath(sample.UserID, sampleID)
	removed := make(map[string]struct{}, 3)
	for _, old := range []*string{oldFastq1, oldFastq2, oldFasta} {
		if old == nil {
			continue
		}
		if _, isKept := keep[*old]; isKept {
			continue
		}
		if _, alreadyRemoved := removed[*old]; alreadyRemoved {
			continue
		}
		removed[*old] = struct{}{}
		if err := os.Remove(filepath.Join(sampleDir, *old)); err != nil {
			s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
				"SampleService", "AttachFiles", logging.DeleteFileError, err,
				zap.String("sample_id", sampleID.String()),
			)...)
		}
	}

	return nil
}

func (s *sampleService) Update(
	ctx context.Context, sampleID, userID uuid.UUID,
	input models.SampleUpdateDTO,
	language string) (*models.SampleResponse, error) {
	existingSample, err := s.Repo.GetSampleByID(ctx, sampleID)
	if errors.Is(err, apperrors.ErrNotFound) {
		s.Logger.Error("Service Error",
			logging.ServiceLogging(ctx,
				"SampleService", "Update",
				logging.DatabaseNotFoundError, err,
				zap.String("sample_id", sampleID.String()),
			)...)
		return nil, apperrors.ErrNotFound
	}
	if err != nil {
		s.Logger.Error("Service Error",
			logging.ServiceLogging(ctx,
				"SampleService", "Update",
				logging.DatabaseError, err,
				zap.String("sample_id", sampleID.String()),
			)...)
		return nil, apperrors.ErrInternal
	}

	if userID != uuid.Nil && userID != existingSample.UserID {
		s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
			"SampleService", "Update", logging.Unauthorized, err,
			zap.String("sample_id", sampleID.String()),
		)...)
		return nil, apperrors.ErrUnauthorized
	}

	if input.CountryCode != nil {
		country, err := s.CountryRepo.GetCountryByCode(ctx, *input.CountryCode)
		if err != nil {
			if errors.Is(err, apperrors.ErrNotFound) {
				s.Logger.Error("Service Error",
					logging.ServiceLogging(ctx,
						"SampleService", "Update",
						logging.ExternalRepositoryNotFoundError, err,
						zap.String("sample_id", sampleID.String()),
					)...)
				return nil, apperrors.ErrInvalidCountryCode
			}
			s.Logger.Error("Service Error",
				logging.ServiceLogging(ctx,
					"SampleService", "Update",
					logging.ExternalRepositoryError, err,
					zap.String("sample_id", sampleID.String()),
				)...)
			return nil, apperrors.ErrInternal
		}
		existingSample.CountryID = country.ID
		existingSample.Country = *country
	}

	if input.UserID != nil {
		user, err := s.UserRepo.GetUserByID(ctx, *input.UserID)
		if err != nil {
			if errors.Is(err, apperrors.ErrNotFound) {
				s.Logger.Error("Service Error",
					logging.ServiceLogging(ctx,
						"SampleService", "Update",
						logging.ExternalRepositoryNotFoundError, err,
						zap.String("sample_id", sampleID.String()),
					)...)
				return nil, apperrors.ErrUserNotFound
			}
			s.Logger.Error("Service Error",
				logging.ServiceLogging(ctx,
					"SampleService", "Update",
					logging.ExternalRepositoryError, err,
					zap.String("sample_id", sampleID.String()),
				)...)
			return nil, apperrors.ErrInternal
		}
		existingSample.UserID = user.ID
		existingSample.User = *user
	}

	if input.OriginID != nil {
		origin, err := s.OriginRepo.GetOriginByID(ctx, *input.OriginID)
		if err != nil {
			if errors.Is(err, apperrors.ErrNotFound) {
				s.Logger.Error("Service Error",
					logging.ServiceLogging(ctx,
						"SampleService", "Update",
						logging.ExternalRepositoryNotFoundError, err,
						zap.String("sample_id", sampleID.String()),
					)...)
				return nil, apperrors.ErrOriginNotFound
			}
			s.Logger.Error("Service Error",
				logging.ServiceLogging(ctx,
					"SampleService", "Update",
					logging.ExternalRepositoryError, err,
					zap.String("sample_id", sampleID.String()),
				)...)
			return nil, apperrors.ErrInternal
		}
		existingSample.OriginID = origin.ID
		existingSample.Origin = *origin
	}

	if input.SampleSourceID != nil {
		sampleSource, err := s.SampleSourceRepo.GetSampleSourceByID(ctx,
			*input.SampleSourceID)
		if err != nil {
			if errors.Is(err, apperrors.ErrNotFound) {
				s.Logger.Error("Service Error",
					logging.ServiceLogging(ctx,
						"SampleService", "Update",
						logging.ExternalRepositoryNotFoundError, err,
						zap.String("sample_id", sampleID.String()),
					)...)
				return nil, apperrors.ErrSampleSourceNotFound
			}
			s.Logger.Error("Service Error",
				logging.ServiceLogging(ctx,
					"SampleService", "Update",
					logging.ExternalRepositoryError, err,
					zap.String("sample_id", sampleID.String()),
				)...)
			return nil, apperrors.ErrInternal
		}
		existingSample.SampleSourceID = sampleSource.ID
		existingSample.SampleSource = *sampleSource
	}

	if input.MicroorganismID != nil {
		microorganism, err := s.MicroorganismRepo.GetMicroorganismByID(ctx,
			*input.MicroorganismID)
		if err != nil {
			if errors.Is(err, apperrors.ErrNotFound) {
				s.Logger.Error("Service Error",
					logging.ServiceLogging(ctx,
						"SampleService", "Update",
						logging.ExternalRepositoryNotFoundError, err,
						zap.String("sample_id", sampleID.String()),
					)...)
				return nil, apperrors.ErrMicroorganismNotFound
			}
			s.Logger.Error("Service Error",
				logging.ServiceLogging(ctx,
					"SampleService", "Update",
					logging.ExternalRepositoryError, err,
					zap.String("sample_id", sampleID.String()),
				)...)
			return nil, apperrors.ErrInternal
		}
		existingSample.MicroorganismID = microorganism.ID
		existingSample.Microorganism = *microorganism
	}

	if input.SequencerID != nil {
		sequencer, err := s.SequencerRepo.GetSequencerByID(ctx,
			*input.SequencerID)
		if err != nil {
			if errors.Is(err, apperrors.ErrNotFound) {
				s.Logger.Error("Service Error",
					logging.ServiceLogging(ctx,
						"SampleService", "Update",
						logging.ExternalRepositoryNotFoundError, err,
						zap.String("sample_id", sampleID.String()),
					)...)
				return nil, apperrors.ErrSequencerNotFound
			}
			s.Logger.Error("Service Error",
				logging.ServiceLogging(ctx,
					"SampleService", "Update",
					logging.ExternalRepositoryError, err,
					zap.String("sample_id", sampleID.String()),
				)...)
			return nil, apperrors.ErrInternal
		}
		existingSample.SequencerID = sequencer.ID
		existingSample.Sequencer = *sequencer
	}

	if input.LaboratoryID != nil {
		laboratory, err := s.LaboratoryRepo.GetLaboratoryByID(ctx,
			*input.LaboratoryID)
		if err != nil {
			if errors.Is(err, apperrors.ErrNotFound) {
				s.Logger.Error("Service Error",
					logging.ServiceLogging(ctx,
						"SampleService", "Update",
						logging.ExternalRepositoryNotFoundError, err,
						zap.String("sample_id", sampleID.String()),
					)...)
				return nil, apperrors.ErrLaboratoryNotFound
			}
			s.Logger.Error("Service Error",
				logging.ServiceLogging(ctx,
					"SampleService", "Update",
					logging.ExternalRepositoryError, err,
					zap.String("sample_id", sampleID.String()),
				)...)
			return nil, apperrors.ErrInternal
		}
		existingSample.LaboratoryID = laboratory.ID
		existingSample.Laboratory = *laboratory
	}

	if input.HealthServiceID != nil {
		healthService, err := s.HealthServiceRepo.GetHealthServiceByID(ctx,
			*input.HealthServiceID)
		if err != nil {
			if errors.Is(err, apperrors.ErrNotFound) {
				s.Logger.Error("Service Error",
					logging.ServiceLogging(ctx,
						"SampleService", "Update",
						logging.ExternalRepositoryNotFoundError, err,
						zap.String("sample_id", sampleID.String()),
					)...)
				return nil, apperrors.ErrHealthServiceNotFound
			}
			s.Logger.Error("Service Error",
				logging.ServiceLogging(ctx,
					"SampleService", "Update",
					logging.ExternalRepositoryError, err,
					zap.String("sample_id", sampleID.String()),
				)...)
			return nil, apperrors.ErrInternal
		}
		existingSample.HealthServiceID = healthService.ID
		existingSample.HealthService = *healthService
	}

	validations.ApplySampleUpdate(existingSample, &input)

	if err := s.Repo.UpdateSample(ctx, existingSample); err != nil {
		s.Logger.Error("Service Error",
			logging.ServiceLogging(ctx,
				"SampleService", "Update",
				logging.DatabaseError, err,
				zap.String("sample_id", sampleID.String()),
			)...)
		return nil, apperrors.ErrInternal
	}

	response := existingSample.ToResponse(language)
	return &response, nil
}

func (s *sampleService) Delete(ctx context.Context,
	sampleID, userID uuid.UUID) error {
	sample, err := s.Repo.GetSampleByID(ctx, sampleID)
	if errors.Is(err, apperrors.ErrNotFound) {
		s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
			"SampleService", "Delete", logging.DatabaseNotFoundError, err,
			zap.String("sample_id", sampleID.String()),
		)...)
		return apperrors.ErrNotFound
	}

	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"SampleService", "Delete", logging.DatabaseError, err,
			zap.String("sample_id", sampleID.String()),
		)...)
		return apperrors.ErrInternal
	}

	if userID != uuid.Nil && userID != sample.UserID {
		s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
			"SampleService", "Delete", logging.Unauthorized, err,
			zap.String("sample_id", sampleID.String()),
		)...)
		return apperrors.ErrUnauthorized
	}

	if err := s.Repo.DeleteSample(ctx, sample); err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"SampleService", "Delete", logging.DatabaseError, err,
			zap.String("sample_id", sampleID.String()),
		)...)
		return apperrors.ErrInternal
	}

	uploadDir := s.getSampleFolderPath(sample.UserID, sampleID)
	if err := os.RemoveAll(uploadDir); err != nil {
		s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
			"SampleService", "Delete", logging.DeleteFolderError, err,
			zap.String("sample_id", sampleID.String()),
		)...)
	}

	return nil
}
