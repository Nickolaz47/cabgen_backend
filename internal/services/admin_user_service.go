package services

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/CABGenOrg/cabgen_backend/internal/apperrors"
	"github.com/CABGenOrg/cabgen_backend/internal/logging"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/queue/tasks"
	"github.com/CABGenOrg/cabgen_backend/internal/security"
	"github.com/CABGenOrg/cabgen_backend/internal/translation"
	"github.com/CABGenOrg/cabgen_backend/internal/validations"
	"github.com/google/uuid"
	"github.com/hibiken/asynq"
	"go.uber.org/zap"
)

type AdminUserService interface {
	Find(ctx context.Context, filter models.AdminUserFilter, offset int,
		language string) (
		[]models.AdminUserResponse, int, error)
	FindAllUsernames(ctx context.Context) ([]string, error)
	FindByID(ctx context.Context, ID uuid.UUID, language string) (
		*models.AdminUserResponse, error)
	FindByUsername(ctx context.Context, username, language string) (
		*models.AdminUserResponse, error)
	FindByEmail(ctx context.Context, email, language string) (
		*models.AdminUserResponse, error)
	Create(ctx context.Context, input models.AdminUserCreateInput,
		adminName, language string) (*models.AdminUserResponse, error)
	Update(ctx context.Context, ID uuid.UUID,
		input models.AdminUserUpdateInput, language string) (
		*models.AdminUserResponse, error)
	ActivateUser(ctx context.Context, ID uuid.UUID, adminName string) error
	DeactivateUser(ctx context.Context, ID uuid.UUID) error
	Delete(ctx context.Context, ID uuid.UUID) error
}

type adminUserService struct {
	Repo        UserRepository
	CountryRepo CountryRepository
	TicketRepo  TicketRepository
	Hasher      security.PasswordHasher
	AsynqClient TaskQueue
	Logger      *zap.Logger
	RootDir     string
}

func NewAdminUserService(
	repo UserRepository,
	countryRepo CountryRepository,
	ticketRepo TicketRepository,
	hasher security.PasswordHasher,
	asynqClient TaskQueue,
	logger *zap.Logger,
	rootDir string,
) AdminUserService {
	return &adminUserService{
		Repo:        repo,
		CountryRepo: countryRepo,
		TicketRepo:  ticketRepo,
		Hasher:      hasher,
		AsynqClient: asynqClient,
		Logger:      logger,
		RootDir:     rootDir,
	}
}

func (s *adminUserService) Find(
	ctx context.Context,
	filter models.AdminUserFilter,
	offset int,
	language string) ([]models.AdminUserResponse, int, error) {
	users, total, err := s.Repo.GetUsers(ctx, filter, ListPageLimit, offset)
	if err != nil {
		s.Logger.Error("Service Error",
			logging.ServiceLogging(ctx,
				"AdminUserService", "Find", logging.DatabaseError, err,
			)...)
		return nil, 0, apperrors.ErrInternal
	}

	responses := make([]models.AdminUserResponse, len(users))
	for i, user := range users {
		responses[i] = user.ToAdminResponse(language)
	}

	return responses, TotalPages(total), nil
}

func (s *adminUserService) FindAllUsernames(ctx context.Context) ([]string, error) {
	users, _, err := s.Repo.GetUsers(ctx, models.AdminUserFilter{}, 0, 0)
	if err != nil {
		s.Logger.Error("Service Error",
			logging.ServiceLogging(ctx,
				"AdminUserService", "FindAllUsernames",
				logging.DatabaseError, err,
			)...)
		return nil, apperrors.ErrInternal
	}

	usernames := make([]string, len(users))
	for i, user := range users {
		usernames[i] = user.Username
	}

	return usernames, nil
}

func (s *adminUserService) FindByID(ctx context.Context, ID uuid.UUID, language string) (*models.AdminUserResponse, error) {
	user, err := s.Repo.GetUserByID(ctx, ID)
	if errors.Is(err, apperrors.ErrNotFound) {
		s.Logger.Error("Service Error",
			logging.ServiceLogging(ctx,
				"AdminUserService", "FindByID", logging.DatabaseNotFoundError, err,
			)...)
		return nil, apperrors.ErrNotFound
	}

	if err != nil {
		s.Logger.Error("Service Error",
			logging.ServiceLogging(ctx,
				"AdminUserService", "FindByID", logging.DatabaseError, err,
			)...)
		return nil, apperrors.ErrInternal
	}

	response := user.ToAdminResponse(language)
	return &response, nil
}

func (s *adminUserService) FindByUsername(ctx context.Context, username,
	language string) (*models.AdminUserResponse, error) {
	user, err := s.Repo.GetUserByUsername(ctx, username)
	if errors.Is(err, apperrors.ErrNotFound) {
		s.Logger.Error("Service Error",
			logging.ServiceLogging(ctx,
				"AdminUserService", "FindByUsername",
				logging.DatabaseNotFoundError, err)...)
		return nil, apperrors.ErrNotFound
	}

	if err != nil {
		s.Logger.Error("Service Error",
			logging.ServiceLogging(ctx,
				"AdminUserService", "FindByUsername", logging.DatabaseError,
				err)...)
		return nil, apperrors.ErrInternal
	}

	response := user.ToAdminResponse(language)
	return &response, nil
}

func (s *adminUserService) FindByEmail(ctx context.Context, email,
	language string) (*models.AdminUserResponse, error) {
	user, err := s.Repo.GetUserByEmail(ctx, email)
	if errors.Is(err, apperrors.ErrNotFound) {
		s.Logger.Error("Service Error",
			logging.ServiceLogging(ctx,
				"AdminUserService", "FindByEmail",
				logging.DatabaseNotFoundError, err)...)
		return nil, apperrors.ErrNotFound
	}

	if err != nil {
		s.Logger.Error("Service Error",
			logging.ServiceLogging(ctx,
				"AdminUserService", "FindByEmail", logging.DatabaseError, err,
			)...)
		return nil, apperrors.ErrInternal
	}

	response := user.ToAdminResponse(language)
	return &response, nil
}

func (s *adminUserService) Create(
	ctx context.Context,
	input models.AdminUserCreateInput,
	adminName, language string) (*models.AdminUserResponse, error) {
	existingUser, err := s.Repo.ExistsByEmail(ctx, &input.Email, uuid.Nil)
	if err != nil && !errors.Is(err, apperrors.ErrNotFound) {
		s.Logger.Error("Service Error",
			logging.ServiceLogging(ctx,
				"AdminUserService", "Create", logging.DatabaseError, err,
			)...)
		return nil, apperrors.ErrInternal
	}
	if existingUser != nil {
		s.Logger.Error("Service Error",
			logging.ServiceLogging(ctx,
				"AdminUserService", "Create",
				logging.DatabaseConflictEmailError, err,
			)...)
		return nil, apperrors.ErrConflictEmail
	}

	existingUser, err = s.Repo.ExistsByUsername(ctx, &input.Username, uuid.Nil)
	if err != nil && !errors.Is(err, apperrors.ErrNotFound) {
		s.Logger.Error("Service Error",
			logging.ServiceLogging(ctx,
				"AdminUserService", "Create",
				logging.DatabaseError, err,
			)...)
		return nil, apperrors.ErrInternal
	}
	if existingUser != nil {
		s.Logger.Error("Service Error",
			logging.ServiceLogging(ctx,
				"AdminUserService", "Create",
				logging.DatabaseConflictUsernameError, err,
			)...)
		return nil, apperrors.ErrConflictUsername
	}

	hashedPassword, err := s.Hasher.Hash(input.Password)
	if err != nil {
		s.Logger.Error("Service Error",
			logging.ServiceLogging(ctx,
				"AdminUserService", "Create",
				logging.HasherError, err,
			)...)
		return nil, apperrors.ErrInternal
	}

	country, err := s.CountryRepo.GetCountryByCode(ctx, input.CountryCode)
	if err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			s.Logger.Error("Service Error",
				logging.ServiceLogging(ctx,
					"AdminUserService", "Create",
					logging.ExternalRepositoryNotFoundError, err,
				)...)
			return nil, apperrors.ErrInvalidCountryCode
		}
		s.Logger.Error("Service Error",
			logging.ServiceLogging(ctx,
				"AdminUserService", "Create",
				logging.ExternalRepositoryError, err,
			)...)
		return nil, apperrors.ErrInternal
	}

	activatedOn := time.Now()
	user := models.User{
		Name:            input.Name,
		Username:        input.Username,
		Email:           input.Email,
		Password:        hashedPassword,
		CountryID:       country.ID,
		Language:        translation.ParseLanguage(language),
		UserRole:        input.UserRole,
		IsActive:        input.IsActive,
		IsPartOfNetwork: *input.IsPartOfNetwork,
		Interest:        input.Interest,
		Role:            input.Role,
		Institution:     input.Institution,
		CreatedBy:       adminName,
		ActivatedBy:     &adminName,
		ActivatedOn:     &activatedOn,
	}

	if err := s.Repo.CreateUser(ctx, &user); err != nil {
		s.Logger.Error("Service Error",
			logging.ServiceLogging(ctx,
				"AdminUserService", "Create",
				logging.DatabaseError, err,
			)...)
		return nil, apperrors.ErrInternal
	}

	user.Country = *country

	response := user.ToAdminResponse(language)
	return &response, nil
}

func (s *adminUserService) Update(
	ctx context.Context, ID uuid.UUID,
	input models.AdminUserUpdateInput,
	language string) (*models.AdminUserResponse, error) {
	if input.Language != nil {
		parsed := translation.ParseLanguage(*input.Language)
		input.Language = &parsed
	}

	existingUser, err := s.Repo.GetUserByID(
		ctx, ID,
	)
	if errors.Is(err, apperrors.ErrNotFound) {
		s.Logger.Error("Service Error",
			logging.ServiceLogging(ctx,
				"AdminUserService", "Update",
				logging.DatabaseNotFoundError, err,
			)...)
		return nil, apperrors.ErrNotFound
	}
	if err != nil {
		s.Logger.Error("Service Error",
			logging.ServiceLogging(ctx,
				"AdminUserService", "Update",
				logging.DatabaseError, err,
			)...)
		return nil, apperrors.ErrInternal
	}

	if input.Email != nil {
		duplicate, err := s.Repo.ExistsByEmail(ctx, input.Email, ID)
		if err != nil && !errors.Is(err, apperrors.ErrNotFound) {
			s.Logger.Error("Service Error",
				logging.ServiceLogging(ctx,
					"AdminUserService", "Update",
					logging.DatabaseError, err,
				)...)
			return nil, apperrors.ErrInternal
		}
		if duplicate != nil {
			s.Logger.Error("Service Error",
				logging.ServiceLogging(ctx,
					"AdminUserService", "Update",
					logging.DatabaseConflictEmailError, err,
				)...)
			return nil, apperrors.ErrConflictEmail
		}
	}

	if input.Username != nil {
		duplicate, err := s.Repo.ExistsByUsername(ctx, input.Username, ID)
		if err != nil && !errors.Is(err, apperrors.ErrNotFound) {
			s.Logger.Error("Service Error",
				logging.ServiceLogging(ctx,
					"AdminUserService", "Update",
					logging.DatabaseError, err,
				)...)
			return nil, apperrors.ErrInternal
		}
		if duplicate != nil {
			s.Logger.Error("Service Error",
				logging.ServiceLogging(ctx,
					"AdminUserService", "Update",
					logging.DatabaseConflictUsernameError, err,
				)...)
			return nil, apperrors.ErrConflictUsername
		}
	}

	var hashedPassword string
	if input.Password != nil {
		hashedPassword, err = s.Hasher.Hash(*input.Password)
		if err != nil {
			s.Logger.Error("Service Error",
				logging.ServiceLogging(ctx,
					"AdminUserService", "Update",
					logging.HasherError, err,
				)...)
			return nil, apperrors.ErrInternal
		}

		input.Password = &hashedPassword
	}

	if input.CountryCode != nil {
		country, err := s.CountryRepo.GetCountryByCode(ctx, *input.CountryCode)
		if err != nil {
			if errors.Is(err, apperrors.ErrNotFound) {
				s.Logger.Error("Service Error",
					logging.ServiceLogging(ctx,
						"AdminUserService", "Update",
						logging.ExternalRepositoryNotFoundError, err,
					)...)
				return nil, apperrors.ErrInvalidCountryCode
			}
			s.Logger.Error("Service Error",
				logging.ServiceLogging(ctx,
					"AdminUserService", "Update",
					logging.ExternalRepositoryError, err,
				)...)
			return nil, apperrors.ErrInternal
		}
		existingUser.CountryID = country.ID
		existingUser.Country = *country
	}

	validations.ApplyAdminUpdateToUser(existingUser, &input)

	if err := s.Repo.UpdateUser(ctx, existingUser); err != nil {
		s.Logger.Error("Service Error",
			logging.ServiceLogging(ctx,
				"AdminUserService", "Update",
				logging.DatabaseError, err,
			)...)
		return nil, apperrors.ErrInternal
	}

	response := existingUser.ToAdminResponse(language)
	return &response, nil
}

func (s *adminUserService) ActivateUser(ctx context.Context, ID uuid.UUID,
	adminName string) error {
	user, err := s.Repo.GetUserByID(ctx, ID)
	if err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			s.Logger.Error("Service Error",
				logging.ServiceLogging(ctx,
					"AdminUserService", "ActivateUser",
					logging.DatabaseNotFoundError, err,
					zap.String("user_id", ID.String()),
				)...)
			return apperrors.ErrNotFound
		}
		s.Logger.Error("Service Error",
			logging.ServiceLogging(ctx,
				"AdminUserService", "ActivateUser",
				logging.DatabaseError, err,
				zap.String("user_id", ID.String()),
			)...)
		return apperrors.ErrInternal
	}

	if user.IsActive {
		return nil
	}

	isFirstActivation := user.ActivatedOn == nil && user.ActivatedBy == nil

	activatedOn := time.Now()
	user.IsActive = true
	user.ActivatedBy = &adminName
	user.ActivatedOn = &activatedOn

	var taskInfo *asynq.TaskInfo
	if isFirstActivation {
		task, err := tasks.NewWelcomeEmailTask(user.ID)
		if err != nil {
			s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
				"AdminUserService", "ActivateUser", logging.AsynqTaskError,
				err,
				zap.String("user_id", ID.String()),
			)...)
			return apperrors.ErrInternal
		}

		taskInfo, err = s.AsynqClient.EnqueueContext(ctx, task,
			asynq.Queue(tasks.QueueEmail), asynq.ProcessIn(CommitGrace))
		if err != nil {
			s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
				"AdminUserService", "ActivateUser",
				logging.RedisDispatchError, err,
				zap.String("user_id", ID.String()),
			)...)
			return apperrors.ErrInternal
		}

		s.Logger.Info("Redis Task Info", logging.ServiceInfoLogging(ctx,
			"AdminUserService", "ActivateUser",
			logging.TaskEnqueuedSuccess, zap.String("task_id", taskInfo.ID),
			zap.String("queue", taskInfo.Queue),
			zap.String("user_id", ID.String()),
		)...)
	}

	if err := s.Repo.UpdateUser(ctx, user); err != nil {
		s.Logger.Error("Service Error",
			logging.ServiceLogging(ctx,
				"AdminUserService", "ActivateUser",
				logging.DatabaseError, err,
				zap.String("user_id", ID.String()),
			)...)
		if taskInfo != nil {
			DeleteScheduledTask(ctx, s.AsynqClient, s.Logger,
				"AdminUserService", "ActivateUser", tasks.QueueEmail,
				taskInfo.ID)
		}
		return apperrors.ErrInternal
	}

	return nil
}

func (s *adminUserService) DeactivateUser(ctx context.Context,
	ID uuid.UUID) error {
	user, err := s.Repo.GetUserByID(ctx, ID)
	if err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			s.Logger.Error("Service Error",
				logging.ServiceLogging(ctx,
					"AdminUserService", "DeactivateUser",
					logging.DatabaseNotFoundError, err,
					zap.String("user_id", ID.String()),
				)...)
			return apperrors.ErrNotFound
		}
		s.Logger.Error("Service Error",
			logging.ServiceLogging(ctx,
				"AdminUserService", "DeactivateUser",
				logging.DatabaseError, err,
				zap.String("user_id", ID.String()),
			)...)
		return apperrors.ErrInternal
	}

	if !user.IsActive {
		return nil
	}

	user.IsActive = false

	if err := s.Repo.UpdateUser(ctx, user); err != nil {
		s.Logger.Error("Service Error",
			logging.ServiceLogging(ctx,
				"AdminUserService", "DeactivateUser",
				logging.DatabaseError, err,
				zap.String("user_id", ID.String()),
			)...)
		return apperrors.ErrInternal
	}

	return nil
}

func (s *adminUserService) Delete(ctx context.Context, ID uuid.UUID) error {
	user, err := s.Repo.GetUserByID(ctx, ID)
	if errors.Is(err, apperrors.ErrNotFound) {
		s.Logger.Error("Service Error",
			logging.ServiceLogging(ctx,
				"AdminUserService", "Delete",
				logging.DatabaseNotFoundError, err,
				zap.String("user_id", ID.String()),
			)...)
		return apperrors.ErrNotFound
	}

	if err != nil {
		s.Logger.Error("Service Error",
			logging.ServiceLogging(ctx,
				"AdminUserService", "Delete",
				logging.DatabaseError, err,
				zap.String("user_id", ID.String()),
			)...)
		return apperrors.ErrInternal
	}

	if err := s.TicketRepo.UnassignTicketsByAdminID(ctx, ID); err != nil {
		s.Logger.Error("Service Error",
			logging.ServiceLogging(ctx,
				"AdminUserService", "Delete",
				logging.DatabaseError, err,
				zap.String("user_id", ID.String()),
			)...)
		return apperrors.ErrInternal
	}

	if err := s.Repo.DeleteUser(ctx, user); err != nil {
		s.Logger.Error("Service Error",
			logging.ServiceLogging(ctx,
				"AdminUserService", "Delete",
				logging.DatabaseError, err,
				zap.String("user_id", ID.String()),
			)...)
		return apperrors.ErrInternal
	}

	userFolder := filepath.Join(s.RootDir, "uploads", "users", user.ID.String())
	go func() {
		if err := os.RemoveAll(userFolder); err != nil {
			s.Logger.Warn("Service Warning",
				logging.ServiceLogging(ctx,
					"AdminUserService", "Delete",
					logging.DeleteFolderError, err,
					zap.String("user_id", user.ID.String()),
				)...)
		}
	}()

	return nil
}
