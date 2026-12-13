package container

import (
	"github.com/CABGenOrg/cabgen_backend/internal/auth"
	"github.com/CABGenOrg/cabgen_backend/internal/db"
	adminUser "github.com/CABGenOrg/cabgen_backend/internal/handlers/admin/user"
	"github.com/CABGenOrg/cabgen_backend/internal/handlers/common/user"
	"github.com/CABGenOrg/cabgen_backend/internal/repositories"
	"github.com/CABGenOrg/cabgen_backend/internal/security"
	"github.com/CABGenOrg/cabgen_backend/internal/services"
	"go.uber.org/zap"
)

func BuildUserService(db db.Database, taskQueue services.TaskQueue,
	logger *zap.Logger, rootDir string) *services.UserService {
	userRepo := repositories.NewUserRepo(db)
	countryRepo := repositories.NewCountryRepo(db)
	emailUpdateRepo := repositories.NewEmailUpdateRepo(db)
	ticketRepo := repositories.NewTicketRepo(db)
	hasher := security.NewPasswordHasher()
	userService := services.NewUserService(
		userRepo, countryRepo, emailUpdateRepo, ticketRepo, hasher,
		taskQueue, logger, rootDir)

	return userService
}

func BuildAdminUserService(db db.Database, taskQueue services.TaskQueue,
	logger *zap.Logger, rootDir string) *services.AdminUserService {
	userRepo := repositories.NewUserRepo(db)
	countryRepo := repositories.NewCountryRepo(db)
	ticketRepo := repositories.NewTicketRepo(db)
	hasher := security.NewPasswordHasher()
	adminUserService := services.NewAdminUserService(
		userRepo, countryRepo, ticketRepo, hasher, taskQueue, logger,
		rootDir)

	return adminUserService
}

func BuildUserHandler(svc *services.UserService,
	authCfg auth.Config) *user.UserHandler {
	return user.NewUserHandler(svc, authCfg)
}

func BuildAdminUserHandler(svc *services.AdminUserService) *adminUser.AdminUserHandler {
	return adminUser.NewAdminUserHandler(svc)
}
