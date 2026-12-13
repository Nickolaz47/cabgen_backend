package services

import (
	"context"
	"errors"
	"fmt"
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

type UserRepository interface {
	GetUsers(ctx context.Context, filter models.AdminUserFilter,
		limit, offset int) ([]models.User, int64, error)
	GetUserByID(ctx context.Context, ID uuid.UUID) (*models.User, error)
	GetUserByUsername(ctx context.Context, username string) (*models.User, error)
	GetUserByEmail(ctx context.Context, email string) (*models.User, error)
	ExistsByUsername(ctx context.Context, username *string, ID uuid.UUID) (*models.User, error)
	ExistsByEmail(ctx context.Context, email *string, ID uuid.UUID) (*models.User, error)
	CreateUser(ctx context.Context, user *models.User) error
	UpdateUser(ctx context.Context, user *models.User) error
	DeleteUser(ctx context.Context, user *models.User) error
}

type UserService interface {
	FindByID(ctx context.Context, ID uuid.UUID, language string) (*models.UserResponse, error)
	Update(ctx context.Context, ID uuid.UUID, input models.UserUpdateInput, language string) (*models.UserResponse, error)
	Delete(ctx context.Context, ID uuid.UUID) error
	UpdatePassword(ctx context.Context, ID uuid.UUID, input models.UpdatePasswordInput) error
	RequestEmailUpdate(ctx context.Context, ID uuid.UUID, input models.RequestEmailUpdateInput) error
	ConfirmEmailUpdate(ctx context.Context, ID uuid.UUID, input models.ConfirmEmailUpdateInput) error
}

type userService struct {
	Repo            UserRepository
	CountryRepo     CountryRepository
	EmailUpdateRepo EmailUpdateRepository
	TicketRepo      TicketRepository
	Hasher          security.PasswordHasher
	AsynqClient     TaskQueue
	Logger          *zap.Logger
	RootDir         string
}

func NewUserService(
	repo UserRepository,
	countryRepo CountryRepository,
	emailUpdateRepo EmailUpdateRepository,
	ticketRepo TicketRepository,
	hasher security.PasswordHasher,
	asynqClient TaskQueue,
	logger *zap.Logger,
	rootDir string,
) UserService {
	return &userService{
		Repo:            repo,
		CountryRepo:     countryRepo,
		EmailUpdateRepo: emailUpdateRepo,
		TicketRepo:      ticketRepo,
		Hasher:          hasher,
		AsynqClient:     asynqClient,
		Logger:          logger,
		RootDir:         rootDir,
	}
}

func (s *userService) FindByID(
	ctx context.Context, ID uuid.UUID,
	language string) (*models.UserResponse, error) {
	user, err := s.Repo.GetUserByID(ctx, ID)
	if errors.Is(err, apperrors.ErrNotFound) {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"UserService", "FindByID",
			logging.DatabaseNotFoundError, err,
		)...)
		return nil, apperrors.ErrNotFound
	}

	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"UserService", "FindByID",
			logging.DatabaseError, err,
		)...)
		return nil, apperrors.ErrInternal
	}

	response := user.ToResponse(language)
	return &response, nil
}

func (s *userService) Update(
	ctx context.Context, ID uuid.UUID,
	input models.UserUpdateInput,
	language string) (*models.UserResponse, error) {
	if input.Language != nil {
		parsed := translation.ParseLanguage(*input.Language)
		input.Language = &parsed
	}

	existingUser, err := s.Repo.GetUserByID(ctx, ID)
	if errors.Is(err, apperrors.ErrNotFound) {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"UserService", "Update",
			logging.DatabaseNotFoundError, err,
		)...)
		return nil, apperrors.ErrNotFound
	}
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"UserService", "Update",
			logging.DatabaseError, err,
		)...)
		return nil, apperrors.ErrInternal
	}

	if input.Username != nil {
		duplicate, err := s.Repo.ExistsByUsername(
			ctx,
			input.Username,
			ID,
		)
		if err != nil && !errors.Is(err, apperrors.ErrNotFound) {
			s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
				"UserService", "Update",
				logging.DatabaseError, err,
			)...)
			return nil, apperrors.ErrInternal
		}
		if duplicate != nil {
			s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
				"UserService", "Update",
				logging.DatabaseConflictUsernameError, err,
			)...)
			return nil, apperrors.ErrConflictUsername
		}
	}

	if input.CountryCode != nil {
		country, err := s.CountryRepo.GetCountryByCode(ctx, *input.CountryCode)
		if err != nil {
			if errors.Is(err, apperrors.ErrNotFound) {
				s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
					"UserService", "Update",
					logging.ExternalRepositoryNotFoundError, err,
				)...)
				return nil, apperrors.ErrInvalidCountryCode
			}
			s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
				"UserService", "Update",
				logging.ExternalRepositoryError, err,
			)...)
			return nil, apperrors.ErrInternal
		}
		existingUser.CountryID = country.ID
		existingUser.Country = *country
	}

	validations.ApplyUpdateToUser(existingUser, &input)

	if err := s.Repo.UpdateUser(ctx, existingUser); err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"UserService", "Update",
			logging.DatabaseError, err,
		)...)
		return nil, apperrors.ErrInternal
	}

	response := existingUser.ToResponse(language)
	return &response, nil
}

func (s *userService) Delete(ctx context.Context, ID uuid.UUID) error {
	user, err := s.Repo.GetUserByID(ctx, ID)
	if errors.Is(err, apperrors.ErrNotFound) {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"UserService", "Delete",
			logging.DatabaseNotFoundError, err,
			zap.String("user_id", ID.String()),
		)...)
		return apperrors.ErrNotFound
	}
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"UserService", "Delete",
			logging.DatabaseError, err,
			zap.String("user_id", ID.String()),
		)...)
		return apperrors.ErrInternal
	}

	if user.IsPartOfNetwork {
		s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
			"UserService", "Delete",
			logging.UserPartOfNetworkError, nil,
			zap.String("user_id", user.ID.String()),
		)...)
		return apperrors.ErrUserPartOfNetwork
	}

	userEmail := user.Email
	userName := user.Name

	var taskInfo *asynq.TaskInfo
	if userEmail != "" {
		task, err := tasks.NewUserDeletedEmailTask(userEmail, userName)
		if err != nil {
			s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
				"UserService", "Delete", logging.AsynqTaskError, err,
				zap.String("user_id", user.ID.String()),
			)...)
			return apperrors.ErrInternal
		}

		taskInfo, err = s.AsynqClient.EnqueueContext(ctx, task,
			asynq.Queue(tasks.QueueEmail), asynq.ProcessIn(CommitGrace))
		if err != nil {
			s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
				"UserService", "Delete", logging.RedisDispatchError, err,
				zap.String("user_id", user.ID.String()),
			)...)
			return apperrors.ErrInternal
		}
	}

	if err := s.TicketRepo.UnassignTicketsByAdminID(ctx, ID); err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"UserService", "Delete",
			logging.DatabaseError, err,
			zap.String("user_id", ID.String()),
		)...)
		if taskInfo != nil {
			DeleteScheduledTask(ctx, s.AsynqClient, s.Logger,
				"UserService", "Delete", tasks.QueueEmail, taskInfo.ID)
		}
		return apperrors.ErrInternal
	}

	if err := s.Repo.DeleteUser(ctx, user); err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"UserService", "Delete",
			logging.DatabaseError, err,
			zap.String("user_id", ID.String()),
		)...)
		if taskInfo != nil {
			DeleteScheduledTask(ctx, s.AsynqClient, s.Logger,
				"UserService", "Delete", tasks.QueueEmail, taskInfo.ID)
		}
		return apperrors.ErrInternal
	}

	userFolder := filepath.Join(s.RootDir, "uploads", "users", user.ID.String())
	go func() {
		if err := os.RemoveAll(userFolder); err != nil {
			s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
				"UserService", "Delete", logging.DeleteFolderError, err,
				zap.String("user_id", user.ID.String()),
			)...)
		}
	}()

	return nil
}

func (s *userService) UpdatePassword(ctx context.Context, ID uuid.UUID,
	input models.UpdatePasswordInput) error {
	user, err := s.Repo.GetUserByID(ctx, ID)
	if err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
				"UserService", "UpdatePassword",
				logging.DatabaseNotFoundError, err,
				zap.String("user_id", ID.String()),
			)...)
			return apperrors.ErrNotFound
		}
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"UserService", "UpdatePassword", logging.DatabaseError, err,
			zap.String("user_id", ID.String()),
		)...)
		return apperrors.ErrInternal
	}

	if err := s.Hasher.CheckPassword(user.Password,
		input.CurrentPassword); err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"UserService", "UpdatePassword", logging.HasherError, err,
			zap.String("user_id", ID.String()),
		)...)
		return apperrors.ErrCurrentPasswordMismatch
	}

	hashedPassword, err := s.Hasher.Hash(input.NewPassword)
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"UserService", "UpdatePassword", logging.HasherError, err,
			zap.String("user_id", ID.String()),
		)...)
		return apperrors.ErrInternal
	}

	user.Password = hashedPassword
	if err := s.Repo.UpdateUser(ctx, user); err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"UserService", "UpdatePassword", logging.DatabaseError, err,
			zap.String("user_id", ID.String()),
		)...)
		return apperrors.ErrInternal
	}

	return nil
}

func (s *userService) RequestEmailUpdate(ctx context.Context, ID uuid.UUID,
	input models.RequestEmailUpdateInput) error {
	user, err := s.Repo.GetUserByID(ctx, ID)
	if err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
				"UserService", "RequestEmailUpdate",
				logging.DatabaseNotFoundError, err,
				zap.String("user_id", ID.String()),
			)...)
			return apperrors.ErrNotFound
		}
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"UserService", "RequestEmailUpdate", logging.DatabaseError, err,
			zap.String("user_id", ID.String()),
		)...)
		return apperrors.ErrInternal
	}

	if input.NewEmail == user.Email {
		return apperrors.ErrEmailSame
	}

	existing, err := s.Repo.GetUserByEmail(ctx, input.NewEmail)
	if err != nil && !errors.Is(err, apperrors.ErrNotFound) {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"UserService", "RequestEmailUpdate", logging.DatabaseError, err,
			zap.String("user_id", ID.String()),
		)...)
		return apperrors.ErrInternal
	}
	if existing != nil && existing.ID != ID {
		return apperrors.ErrConflictEmail
	}

	if err := s.EmailUpdateRepo.DeleteRequestsByUserID(ctx, ID); err != nil {
		err = fmt.Errorf("%s: %v", ID, err)
		s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
			"UserService", "RequestEmailUpdate",
			logging.DeleteEmailUpdateRequestError, err,
			zap.String("user_id", ID.String()),
		)...)
	}

	token, err := security.GenerateSecureToken()
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"UserService", "RequestEmailUpdate", logging.HasherError, err,
			zap.String("user_id", ID.String()),
		)...)
		return apperrors.ErrInternal
	}

	expiresAt := time.Now().Add(15 * time.Minute)

	task, err := tasks.NewEmailUpdateConfirmationTask(user.Email, user.Name,
		user.Email, input.NewEmail, token, expiresAt)
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"UserService", "RequestEmailUpdate", logging.AsynqTaskError, err,
			zap.String("user_id", ID.String()),
		)...)
		return apperrors.ErrInternal
	}

	info, err := s.AsynqClient.EnqueueContext(ctx, task,
		asynq.Queue(tasks.QueueEmail), asynq.ProcessIn(CommitGrace))
	if err != nil {
		if errors.Is(err, asynq.ErrDuplicateTask) {
			s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
				"UserService", "RequestEmailUpdate", logging.AsynqTaskError, err,
				zap.String("user_id", ID.String()),
			)...)
			return apperrors.ErrDuplicateTask
		}
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"UserService", "RequestEmailUpdate", logging.RedisDispatchError, err,
			zap.String("user_id", ID.String()),
		)...)
		return apperrors.ErrInternal
	}

	req := models.EmailUpdateRequest{
		UserID:    ID,
		OldEmail:  user.Email,
		NewEmail:  input.NewEmail,
		Token:     token,
		ExpiresAt: expiresAt,
	}

	if err := s.EmailUpdateRepo.CreateRequest(ctx, &req); err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"UserService", "RequestEmailUpdate", logging.DatabaseError, err,
			zap.String("user_id", ID.String()),
		)...)
		DeleteScheduledTask(ctx, s.AsynqClient, s.Logger,
			"UserService", "RequestEmailUpdate", tasks.QueueEmail, info.ID)
		return apperrors.ErrInternal
	}

	return nil
}

func (s *userService) ConfirmEmailUpdate(ctx context.Context, ID uuid.UUID,
	input models.ConfirmEmailUpdateInput) error {
	req, err := s.EmailUpdateRepo.GetByToken(ctx, input.Token)
	if err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			return apperrors.ErrInvalidEmailUpdateToken
		}
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"UserService", "ConfirmEmailUpdate", logging.DatabaseError, err,
			zap.String("user_id", ID.String()),
		)...)
		return apperrors.ErrInternal
	}

	if req.UserID != ID {
		return apperrors.ErrInvalidEmailUpdateToken
	}

	if req.IsExpired() {
		return apperrors.ErrExpiredEmailUpdateToken
	}

	user, err := s.Repo.GetUserByID(ctx, ID)
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"UserService", "ConfirmEmailUpdate", logging.DatabaseError, err,
			zap.String("user_id", ID.String()),
		)...)
		return apperrors.ErrInternal
	}

	user.Email = req.NewEmail
	if err := s.Repo.UpdateUser(ctx, user); err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"UserService", "ConfirmEmailUpdate", logging.DatabaseError, err,
			zap.String("user_id", ID.String()),
		)...)
		return apperrors.ErrInternal
	}

	if err := s.EmailUpdateRepo.DeleteRequestsByUserID(ctx, ID); err != nil {
		err = fmt.Errorf("%s: %v", ID, err)
		s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
			"UserService", "ConfirmEmailUpdate",
			logging.DeleteEmailUpdateRequestError, err,
			zap.String("user_id", ID.String()),
		)...)
	}

	return nil
}
