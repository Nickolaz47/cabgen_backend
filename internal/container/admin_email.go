package container

import (
	"github.com/CABGenOrg/cabgen_backend/internal/db"
	adminEmail "github.com/CABGenOrg/cabgen_backend/internal/handlers/admin/email"
	"github.com/CABGenOrg/cabgen_backend/internal/repositories"
	"github.com/CABGenOrg/cabgen_backend/internal/services"
	"go.uber.org/zap"
)

func BuildAdminEmailService(db db.Database, taskQueue services.TaskQueue,
	logger *zap.Logger) *services.AdminEmailService {
	userRepo := repositories.NewUserRepo(db)
	adminEmailSvc := services.NewAdminEmailService(userRepo, taskQueue,
		logger)

	return adminEmailSvc
}

func BuildAdminEmailHandler(svc *services.AdminEmailService) *adminEmail.AdminEmailHandler {
	return adminEmail.NewAdminEmailHandler(svc)
}
