package container

import (
	"github.com/CABGenOrg/cabgen_backend/internal/db"
	"github.com/CABGenOrg/cabgen_backend/internal/email"
	"github.com/CABGenOrg/cabgen_backend/internal/repositories"
	"github.com/CABGenOrg/cabgen_backend/internal/services"
	"go.uber.org/zap"
)

func BuildEmailService(db db.Database, logger *zap.Logger) services.EmailService {
	userRepo := repositories.NewUserRepo(db)
	analysisRepo := repositories.NewAnalysisRepository(db.DB())
	ticketRepo := repositories.NewTicketRepo(db.DB())
	emailSvc := services.NewEmailService(
		userRepo, analysisRepo, ticketRepo,
		repositories.NewPasswordResetRepo(db.DB()),
		repositories.NewEmailUpdateRepo(db.DB()),
		email.CreateDefaultSender(), logger,
	)

	return emailSvc
}
