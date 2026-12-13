package services

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/CABGenOrg/cabgen_backend/internal/apperrors"
	"github.com/CABGenOrg/cabgen_backend/internal/auth"
	"github.com/CABGenOrg/cabgen_backend/internal/logging"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/queue/tasks"
	"github.com/CABGenOrg/cabgen_backend/internal/security"
	"github.com/CABGenOrg/cabgen_backend/internal/translation"
	"github.com/CABGenOrg/cabgen_backend/internal/validations"
	"github.com/google/uuid"
	"github.com/hibiken/asynq"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

type PasswordResetRepository interface {
	CreateToken(ctx context.Context, reset *models.PasswordReset) error
	GetByToken(ctx context.Context, token string) (*models.PasswordReset, error)
	DeleteTokensByEmail(ctx context.Context, email string) error
}

type AuthService interface {
	Register(ctx context.Context, input models.UserRegisterInput,
		language string) (*models.UserResponse, error)
	Login(ctx context.Context, input models.LoginInput) (*models.Cookies, models.UserRole, error)
	Refresh(ctx context.Context, tokenStr string) (*http.Cookie, models.UserRole, error)
	ForgotPassword(ctx context.Context, input models.ForgotPasswordInput) error
	ResetPassword(ctx context.Context, input models.ResetPasswordInput) error
}

type authService struct {
	UserRepo          UserRepository
	CountryRepo       CountryRepository
	PasswordResetRepo PasswordResetRepository
	Hasher            security.PasswordHasher
	TokenProvider     auth.TokenProvider
	AuthConfig        auth.Config
	Tasks             TaskQueue
	Logger            *zap.Logger
}

func NewAuthService(
	userRepo UserRepository,
	countryRepo CountryRepository,
	passwordResetRepo PasswordResetRepository,
	hasher security.PasswordHasher,
	tokenProvider auth.TokenProvider,
	authCfg auth.Config,
	taskQueue TaskQueue,
	logger *zap.Logger,
) AuthService {
	return &authService{
		UserRepo:          userRepo,
		CountryRepo:       countryRepo,
		PasswordResetRepo: passwordResetRepo,
		Hasher:            hasher,
		TokenProvider:     tokenProvider,
		AuthConfig:        authCfg,
		Tasks:             taskQueue,
		Logger:            logger,
	}
}

func (s *authService) Register(
	ctx context.Context,
	input models.UserRegisterInput,
	language string,
) (*models.UserResponse, error) {
	existingUser, err := s.UserRepo.ExistsByEmail(
		ctx, &input.Email, uuid.Nil,
	)
	if err != nil && !errors.Is(err, apperrors.ErrNotFound) {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"AuthService", "Register", logging.DatabaseError, err,
		)...)
		return nil, apperrors.ErrInternal
	}
	if existingUser != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"AuthService", "Register", logging.DatabaseConflictEmailError, err,
			zap.String("auth_identity", input.Email),
		)...)
		return nil, apperrors.ErrConflictEmail
	}

	existingUser, err = s.UserRepo.ExistsByUsername(ctx, &input.Username, uuid.Nil)
	if err != nil && !errors.Is(err, apperrors.ErrNotFound) {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"AuthService", "Register", logging.DatabaseError, err,
		)...)
		return nil, apperrors.ErrInternal
	}
	if existingUser != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"AuthService", "Register", logging.DatabaseConflictUsernameError, err,
			zap.String("auth_identity", input.Username),
		)...)
		return nil, apperrors.ErrConflictUsername
	}

	if ok := validations.IsEmailMatch(
		input.Email, input.ConfirmEmail); !ok {
		s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
			"AuthService", "Register", logging.EmailMismatchError, err,
			zap.String("auth_identity", input.Email),
		)...)
		return nil, apperrors.ErrEmailMismatch
	}

	if ok := validations.IsPasswordMatch(
		input.Password, input.ConfirmPassword,
	); !ok {
		s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
			"AuthService", "Register", logging.PasswordMismatchError, err,
			zap.String("auth_identity", input.Email),
		)...)
		return nil, apperrors.ErrPasswordMismatch
	}

	hashedPassword, err := s.Hasher.Hash(input.Password)
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"AuthService", "Register", logging.HasherError, err,
		)...)
		return nil, apperrors.ErrInternal
	}

	country, err := s.CountryRepo.GetCountryByCode(ctx, input.CountryCode)
	if err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
				"AuthService", "Register", logging.ExternalRepositoryNotFoundError, err,
			)...)
			return nil, apperrors.ErrInvalidCountryCode
		}
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"AuthService", "Register", logging.ExternalRepositoryError, err,
		)...)
		return nil, apperrors.ErrInternal
	}

	user := models.User{
		Name:            input.Name,
		Username:        input.Username,
		Email:           input.Email,
		Password:        hashedPassword,
		CountryID:       country.ID,
		UserRole:        models.Collaborator,
		Language:        translation.ParseLanguage(language),
		IsPartOfNetwork: *input.IsPartOfNetwork,
		Interest:        input.Interest,
		Role:            input.Role,
		Institution:     input.Institution,
		CreatedBy:       input.Username,
	}
	// Pre-generated so the task can reference the user before insertion
	id, err := uuid.NewV7()
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"AuthService", "Register", logging.GenerateIDError, err,
		)...)
		return nil, apperrors.ErrInternal
	}
	user.ID = id

	task, err := tasks.NewAdminAlertEmailTask(user.ID)
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"AuthService", "Register", logging.AsynqTaskError, err,
		)...)
		return nil, apperrors.ErrInternal
	}

	info, err := s.Tasks.EnqueueContext(ctx, task,
		asynq.Queue(tasks.QueueEmail), asynq.ProcessIn(CommitGrace))
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"AuthService", "Register", logging.RedisDispatchError, err,
		)...)
		return nil, apperrors.ErrInternal
	}
	s.Logger.Info("Redis Task Info", logging.ServiceInfoLogging(ctx,
		"AuthService", "Register", logging.TaskEnqueuedSuccess,
		zap.String("task_id", info.ID),
		zap.String("queue", info.Queue),
	)...)

	if err := s.UserRepo.CreateUser(ctx, &user); err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"AuthService", "Register", logging.DatabaseError, err,
		)...)
		DeleteScheduledTask(ctx, s.Tasks, s.Logger,
			"AuthService", "Register", tasks.QueueEmail, info.ID)
		return nil, apperrors.ErrInternal
	}

	user.Country = *country
	response := user.ToResponse(language)
	return &response, nil
}

func (s *authService) Login(
	ctx context.Context, input models.LoginInput) (*models.Cookies, models.UserRole, error) {
	existingUser, err := s.UserRepo.GetUserByUsername(ctx, input.Username)
	if err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
				"AuthService", "Login", logging.UsernameNotFoundError, err,
				zap.String("auth_identity", input.Username),
			)...)
			return nil, "", apperrors.ErrInvalidCredentials
		}
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"AuthService", "Login", logging.DatabaseError, err,
		)...)
		return nil, "", apperrors.ErrInternal
	}

	if !existingUser.IsActive {
		s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
			"AuthService", "Login", logging.DisabledUserError, err,
			zap.String("auth_identity", input.Username),
		)...)
		return nil, "", apperrors.ErrDisabledUser
	}

	if err = s.Hasher.CheckPassword(existingUser.Password,
		input.Password); err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
				"AuthService", "Login", logging.WrongPasswordError, err,
				zap.String("auth_identity", input.Username),
			)...)
			return nil, "", apperrors.ErrInvalidCredentials
		}
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"AuthService", "Login", logging.HasherError, err,
		)...)
		return nil, "", apperrors.ErrInternal
	}

	accessKey, err := s.AuthConfig.GetSecretKey(auth.Access)
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"AuthService", "Login", logging.GetSecretKeyError, err,
		)...)
		return nil, "", apperrors.ErrInternal
	}

	refreshKey, err := s.AuthConfig.GetSecretKey(auth.Refresh)
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"AuthService", "Login", logging.GetSecretKeyError, err,
		)...)
		return nil, "", apperrors.ErrInternal
	}

	accessToken, err := s.TokenProvider.GenerateToken(
		existingUser.ToToken(), accessKey, auth.AccessTokenExpiration)
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"AuthService", "Login", logging.GenerateTokenError, err,
		)...)
		return nil, "", apperrors.ErrInternal
	}

	refreshToken, err := s.TokenProvider.GenerateToken(
		existingUser.ToToken(), refreshKey, auth.RefreshTokenExpiration)
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"AuthService", "Login", logging.GenerateTokenError, err,
		)...)
		return nil, "", apperrors.ErrInternal
	}

	return &models.Cookies{
		AccessCookie: s.AuthConfig.CreateCookie(
			auth.Access, accessToken, "/",
			auth.AccessCookieExpiration, http.SameSiteLaxMode,
		),
		RefreshCookie: s.AuthConfig.CreateCookie(
			auth.Refresh, refreshToken,
			"/api/auth/refresh", auth.RefreshCookieExpiration,
			http.SameSiteStrictMode,
		),
	}, existingUser.UserRole, nil
}

func (s *authService) Refresh(ctx context.Context, tokenStr string) (*http.Cookie, models.UserRole, error) {
	refreshSecret, err := s.AuthConfig.GetSecretKey(auth.Refresh)
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"AuthService", "Refresh", logging.GetSecretKeyError, err,
		)...)
		return nil, "", apperrors.ErrInternal
	}

	userToken, err := s.TokenProvider.ValidateToken(tokenStr, refreshSecret)
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"AuthService", "Refresh", logging.ValidateTokenError, err,
		)...)
		return nil, "", apperrors.ErrUnauthorized
	}

	accessSecret, err := s.AuthConfig.GetSecretKey(auth.Access)
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"AuthService", "Refresh", logging.GetSecretKeyError, err,
		)...)
		return nil, "", apperrors.ErrInternal
	}

	accessToken, err := s.TokenProvider.GenerateToken(
		*userToken, accessSecret, auth.AccessTokenExpiration)
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"AuthService", "Refresh", logging.GenerateTokenError, err,
		)...)
		return nil, "", apperrors.ErrInternal
	}

	return s.AuthConfig.CreateCookie(
		auth.Access, accessToken,
		"/", auth.AccessCookieExpiration, http.SameSiteLaxMode,
	), userToken.UserRole, nil
}

func (s *authService) ForgotPassword(ctx context.Context,
	input models.ForgotPasswordInput) error {
	user, err := s.UserRepo.GetUserByEmail(ctx, input.Email)
	if err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			s.Logger.Info("Forgot password requested for non-existent email",
				logging.ServiceInfoLogging(ctx,
					"AuthService", "ForgotPassword", "EMAIL_UNKNOWN",
					zap.String("auth_identity", input.Email))...)
			return nil
		}
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"AuthService", "ForgotPassword", logging.DatabaseError, err,
		)...)
		return apperrors.ErrInternal
	}

	// Enqueue first: enqueue failure leaves no partially created state
	tokenStr, err := security.GenerateSecureToken()
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"AuthService", "ForgotPassword", logging.HasherError, err,
		)...)
		return apperrors.ErrInternal
	}

	expiresAt := time.Now().Add(15 * time.Minute)
	task, err := tasks.NewPasswordResetEmailTask(user.Email, user.Name,
		tokenStr, expiresAt)
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"AuthService", "ForgotPassword", logging.AsynqTaskError,
			err,
		)...)
		return apperrors.ErrInternal
	}

	info, err := s.Tasks.EnqueueContext(ctx, task,
		asynq.Queue(tasks.QueueEmail), asynq.ProcessIn(CommitGrace))
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"AuthService", "ForgotPassword",
			logging.RedisDispatchError, err,
		)...)
		return apperrors.ErrInternal
	}
	s.Logger.Info("Redis Task Info", logging.ServiceInfoLogging(ctx,
		"AuthService", "ForgotPassword",
		logging.TaskEnqueuedSuccess, zap.String("task_id", info.ID),
		zap.String("queue", info.Queue),
	)...)

	if err = s.PasswordResetRepo.DeleteTokensByEmail(ctx,
		user.Email); err != nil {
		err = fmt.Errorf("%s: %v", user.Email, err)
		s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
			"AuthService", "ForgotPassword",
			logging.DeletePasswordResetTokenError, err,
		)...)
	}

	reset := models.PasswordReset{
		Email:     user.Email,
		Token:     tokenStr,
		ExpiresAt: expiresAt,
	}

	// DB write; on failure roll back the scheduled task
	if err := s.PasswordResetRepo.CreateToken(ctx, &reset); err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"AuthService", "ForgotPassword", logging.DatabaseError, err,
		)...)
		DeleteScheduledTask(ctx, s.Tasks, s.Logger,
			"AuthService", "ForgotPassword", tasks.QueueEmail, info.ID)
		return apperrors.ErrInternal
	}

	return nil
}

func (s *authService) ResetPassword(ctx context.Context,
	input models.ResetPasswordInput) error {
	reset, err := s.PasswordResetRepo.GetByToken(ctx, input.Token)
	if err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
				"AuthService", "ResetPassword", logging.DatabaseNotFoundError,
				err)...)
			return apperrors.ErrInvalidToken
		}
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"AuthService", "ResetPassword", logging.DatabaseError, err,
		)...)
		return apperrors.ErrInternal
	}

	if reset.IsExpired() {
		if err = s.PasswordResetRepo.DeleteTokensByEmail(ctx,
			reset.Email); err != nil {
			err = fmt.Errorf("%s: %v", reset.Email, err)
			s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
				"AuthService", "ForgotPassword",
				logging.DeletePasswordResetTokenError, err,
			)...)
		}
		return apperrors.ErrExpiredToken
	}

	user, err := s.UserRepo.GetUserByEmail(ctx, reset.Email)
	if err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
				"AuthService", "ResetPassword", logging.DatabaseNotFoundError,
				err, zap.String("auth_identity", reset.Email))...)
			return apperrors.ErrNotFound
		}
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"AuthService", "ResetPassword", logging.DatabaseError, err,
		)...)
		return apperrors.ErrInternal
	}

	hashedPassword, err := s.Hasher.Hash(input.NewPassword)
	if err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"AuthService", "ResetPassword", logging.HasherError, err,
		)...)
		return apperrors.ErrInternal
	}

	user.Password = hashedPassword

	if err := s.UserRepo.UpdateUser(ctx, user); err != nil {
		s.Logger.Error("Service Error", logging.ServiceLogging(ctx,
			"AuthService", "ResetPassword", logging.DatabaseError, err,
		)...)
		return apperrors.ErrInternal
	}

	if err := s.PasswordResetRepo.DeleteTokensByEmail(ctx,
		reset.Email); err != nil {
		err = fmt.Errorf("%s: %v", user.Email, err)
		s.Logger.Warn("Service Warning", logging.ServiceLogging(ctx,
			"AuthService", "ForgotPassword",
			logging.DeletePasswordResetTokenError, err,
		)...)
	}

	return nil
}
