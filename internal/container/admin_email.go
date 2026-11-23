package container

import (
	adminEmail "github.com/CABGenOrg/cabgen_backend/internal/handlers/admin/email"
	"github.com/CABGenOrg/cabgen_backend/internal/repositories"
	"github.com/CABGenOrg/cabgen_backend/internal/services"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func BuildAdminEmailService(db *gorm.DB, taskQueue services.TaskQueue,
	logger *zap.Logger) services.AdminEmailService {
	userRepo := repositories.NewUserRepo(db)
	adminEmailSvc := services.NewAdminEmailService(userRepo, taskQueue,
		logger)

	return adminEmailSvc
}

func BuildAdminEmailHandler(svc services.AdminEmailService) *adminEmail.AdminEmailHandler {
	return adminEmail.NewAdminEmailHandler(svc)
}
