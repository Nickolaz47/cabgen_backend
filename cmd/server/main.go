package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/CABGenOrg/cabgen_backend/internal/auth"
	"github.com/CABGenOrg/cabgen_backend/internal/config"
	"github.com/CABGenOrg/cabgen_backend/internal/container"
	"github.com/CABGenOrg/cabgen_backend/internal/db"
	sampleHandlerPkg "github.com/CABGenOrg/cabgen_backend/internal/handlers/common/sample"
	publicAuthHandler "github.com/CABGenOrg/cabgen_backend/internal/handlers/public/auth"
	healthHandlerPkg "github.com/CABGenOrg/cabgen_backend/internal/handlers/public/health"
	"github.com/CABGenOrg/cabgen_backend/internal/logging"
	"github.com/CABGenOrg/cabgen_backend/internal/middlewares"
	"github.com/CABGenOrg/cabgen_backend/internal/migrations"
	"github.com/CABGenOrg/cabgen_backend/internal/queue"
	"github.com/CABGenOrg/cabgen_backend/internal/repositories"
	"github.com/CABGenOrg/cabgen_backend/internal/routes/admin"
	"github.com/CABGenOrg/cabgen_backend/internal/routes/common"
	"github.com/CABGenOrg/cabgen_backend/internal/routes/public"
	"github.com/CABGenOrg/cabgen_backend/internal/translation"
	"github.com/CABGenOrg/cabgen_backend/internal/utils"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/pressly/goose/v3"
	"go.uber.org/zap"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(),
		syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	// Load env
	cfg, err := config.LoadEnvVariables("")
	if err != nil {
		log.Fatal(err)
	}
	rootDir := cfg.AppRoot

	// Setup database
	mainDriver := "postgres"
	mainDSN := cfg.DatabaseConnectionString

	mainDB, err := db.NewDatabase(ctx, mainDriver, mainDSN)
	if err != nil {
		log.Fatal(err)
	}

	if err := goose.SetDialect("postgres"); err != nil {
		log.Fatal(err)
	}
	goose.SetBaseFS(migrations.FS)
	if err := goose.Up(mainDB.DB(), "."); err != nil {
		log.Fatal(err)
	}

	// Asynq Client
	asynqClient, err := queue.NewAsynqClient(cfg.RedisURL)
	if err != nil {
		log.Fatal(err)
	}

	// Asynq Inspector
	asynqInspector, err := queue.NewAsynqInspector(cfg.RedisURL)
	if err != nil {
		log.Fatal(err)
	}

	// One async dependency for every service (enqueue/cancel/delete)
	taskQueue := queue.NewTaskQueue(asynqClient, asynqInspector)

	// Load translations
	translation.LoadTranslation()

	// Seeder
	if err := utils.Setup(mainDB, utils.SetupConfig{
		RootDir:       cfg.AppRoot,
		AdminPassword: cfg.AdminPassword,
	}); err != nil {
		log.Fatal(err)
	}

	// Logs
	if err := logging.SetupLoggers("./logs/api.log"); err != nil {
		log.Fatal(err)
	}
	defer logging.ConsoleLogger.Sync()
	defer logging.FileLogger.Sync()

	// API Config
	r := gin.New()

	corsConfig := cors.Config{}
	corsConfig.AllowOrigins = []string{cfg.FrontendURL}
	corsConfig.AllowMethods = []string{
		"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS", "HEAD",
	}
	corsConfig.AllowHeaders = []string{
		"Origin",
		"Content-Type",
		"Accept",
		"Authorization",
		"Accept-Language",
		"X-Requested-With",
		"Cache-Control"}
	corsConfig.ExposeHeaders = []string{"Content-Length"}
	corsConfig.AllowCredentials = true
	corsConfig.MaxAge = 12 * time.Hour

	if cfg.Environment != "dev" && cfg.Environment != "" {
		gin.SetMode(gin.ReleaseMode)
	} else {
		gin.SetMode(gin.DebugMode)
	}

	// Auth & Platform Config
	authCfg := auth.Config{
		Environment: cfg.Environment,
		APIHost:     cfg.APIHost,
		AccessKey:   cfg.AccessKey,
		RefreshKey:  cfg.RefreshKey,
	}
	platformCfg := middlewares.PlatformStatusConfig{
		PlatformStatus: cfg.PlatformStatus,
		Auth:           authCfg,
	}

	// Audit Service (needed by the audit middleware below)
	auditSvc := container.BuildAuditService(mainDB, logging.FileLogger)

	r.Use(
		cors.New(corsConfig),
		middlewares.RequestIDMiddleware(),
		middlewares.LoggerMiddleware(logging.ConsoleLogger, logging.FileLogger),
		middlewares.I18nMiddleware(),
		middlewares.OriginCheckMiddleware(middlewares.OriginCheckConfig{
			FrontendURL: cfg.FrontendURL,
		}),
		middlewares.PlatformAccessMiddleware(platformCfg),
		middlewares.AuditMiddleware(auditSvc),
		gin.Recovery(),
	)

	api := r.Group("/api")

	// Services
	authSvc := container.BuildAuthService(mainDB, taskQueue, authCfg,
		logging.FileLogger)

	userSvc := container.BuildUserService(mainDB, taskQueue,
		logging.FileLogger, rootDir)
	admUserSvc := container.BuildAdminUserService(mainDB, taskQueue,
		logging.FileLogger, rootDir)
	labSvc := container.BuildLaboratoryService(mainDB, logging.FileLogger)
	sequencerSvc := container.BuildSequencerService(mainDB,
		logging.FileLogger)
	originSvc := container.BuildOriginService(mainDB, logging.FileLogger)
	sampleSourceSvc := container.BuildSampleSourceService(mainDB,
		logging.FileLogger)
	countrySvc := container.BuildCountryService(mainDB, logging.FileLogger)
	microSvc := container.BuildMicroorganismService(mainDB,
		logging.FileLogger)
	healthServiceSvc := container.BuildHealthServiceService(mainDB,
		logging.FileLogger)
	sampleSvc := container.BuildSampleService(mainDB, rootDir,
		logging.FileLogger)
	analysisSvc := container.BuildAnalysisService(mainDB, taskQueue,
		logging.FileLogger, rootDir)
	ticketSvc := container.BuildTicketService(mainDB, taskQueue,
		logging.FileLogger)
	templateSvc := container.BuildTemplateService(mainDB, countrySvc,
		logging.FileLogger)
	metricsSvc := container.BuildMetricsService(mainDB,
		logging.FileLogger)
	adminEmailSvc := container.BuildAdminEmailService(mainDB, taskQueue,
		logging.FileLogger)
	elapsedTimeSvc := container.BuildElapsedTimeService(mainDB,
		logging.FileLogger)

	// Public handlers
	healthHandler := container.BuildHealthHandler(healthHandlerPkg.Config{
		PlatformStatus: cfg.PlatformStatus,
	})
	pubAuthHandler := container.BuildPublicAuthHandler(authSvc,
		publicAuthHandler.Config{
			Auth:           authCfg,
			PlatformStatus: cfg.PlatformStatus,
		})
	pubCountryHandler := container.BuildPublicCountryHandler(countrySvc)
	contactHandler := container.BuildTicketHandler(ticketSvc)
	metricsHandler := container.BuildMetricsHandler(metricsSvc)
	userMetricsHandler := container.BuildUserMetricsHandler(metricsSvc)

	sampleCfg := sampleHandlerPkg.Config{
		MaxUploadSize: cfg.MaxUploadSize,
	}

	// Common handlers
	authHandler := container.BuildCommonAuthHandler(authSvc)
	userHandler := container.BuildUserHandler(userSvc, authCfg)
	sampleHandler := container.BuildSampleHandler(sampleSvc, templateSvc,
		sampleCfg)
	analysisHandler := container.BuildAnalysisHandler(analysisSvc)

	labRepo := repositories.NewLaboratoryRepo(mainDB)
	seqRepo := repositories.NewSequencerRepo(mainDB)
	hsRepo := repositories.NewHealthServiceRepo(mainDB)
	originRepo := repositories.NewOriginRepo(mainDB)
	microRepo := repositories.NewMicroorganismRepository(mainDB)
	ssRepo := repositories.NewSampleSourceRepo(mainDB)
	selectOptionHandler := container.BuildSelectOptionHandler(
		labRepo,
		seqRepo,
		hsRepo,
		originRepo,
		microRepo,
		ssRepo,
	)
	cityHandler := container.BuildCityHandler()

	// Admin handlers
	adminUserHandler := container.BuildAdminUserHandler(admUserSvc)
	adminLaboratoryHandler := container.BuildAdminLaboratoryHandler(labSvc)
	adminSequencerHandler := container.BuildAdminSequencerHandler(sequencerSvc)
	adminOriginHandler := container.BuildAdminOriginHandler(originSvc)
	adminSampleSourceHandler := container.BuildAdminSampleSourceHandler(
		sampleSourceSvc)
	adminCountryHandler := container.BuildAdminCountryHandler(countrySvc)
	adminMicroHandler := container.BuildAdminMicroorganismHandler(microSvc)
	adminHealthServiceHandler := container.BuildAdminHealthServiceHandler(
		healthServiceSvc)
	adminSampleHandler := container.BuildAdminSampleHandler(sampleSvc,
		templateSvc, sampleCfg)
	adminAnalysisHandler := container.BuildAdminAnalysisHandler(analysisSvc)
	adminTicketHandler := container.BuildAdminTicketHandler(ticketSvc)
	adminMetricsHandler := container.BuildAdminMetricsHandler(metricsSvc)
	adminAuditHandler := container.BuildAdminAuditHandler(auditSvc)
	adminEmailHandler := container.BuildAdminEmailHandler(adminEmailSvc)
	adminElapsedTimeHandler := container.BuildAdminElapsedTimeHandler(
		elapsedTimeSvc)

	// Public routes
	publicRouter := api.Group("",
		middlewares.AdminOnlyPublicBlockMiddleware(platformCfg))
	public.SetupCountryRoutes(publicRouter, pubCountryHandler)
	public.SetupHealthRoute(publicRouter, healthHandler)
	public.SetupPublicAuthRoutes(publicRouter, pubAuthHandler)
	public.SetupContactRoutes(publicRouter, contactHandler)
	public.SetupMetricsRoutes(publicRouter, metricsHandler)

	// Common routes
	commonRouter := api.Group("", middlewares.AuthMiddleware(authCfg),
		middlewares.AdminOnlyMiddleware(platformCfg))
	common.SetupCommonAuthRoutes(commonRouter, authHandler)
	common.SetupUserRoutes(commonRouter, userHandler)
	common.SetupSampleRoutes(commonRouter, sampleHandler)
	common.SetupAnalysisRoutes(commonRouter, analysisHandler, platformCfg)
	common.SetupSelectOptionRoutes(commonRouter, selectOptionHandler)
	common.SetupUserMetricsRoutes(commonRouter, userMetricsHandler)
	common.SetupCityRoutes(commonRouter, cityHandler)

	// Admin routes
	adminRouter := api.Group("/admin", middlewares.AuthMiddleware(authCfg),
		middlewares.AdminMiddleware(), middlewares.AdminOnlyMiddleware(platformCfg))
	admin.SetupAdminUserRoutes(adminRouter, adminUserHandler)
	admin.SetupAdminSequencerRoutes(adminRouter, adminSequencerHandler)
	admin.SetupAdminLaboratoryRoutes(adminRouter, adminLaboratoryHandler)
	admin.SetupAdminOriginRoutes(adminRouter, adminOriginHandler)
	admin.SetupAdminSampleSourceRoutes(adminRouter, adminSampleSourceHandler)
	admin.SetupAdminCountryRoutes(adminRouter, adminCountryHandler)
	admin.SetupAdminMicroorganismRoutes(adminRouter, adminMicroHandler)
	admin.SetupAdminHealthServiceRoutes(adminRouter, adminHealthServiceHandler)
	admin.SetupAdminSampleRoutes(adminRouter, adminSampleHandler)
	admin.SetupAdminAnalysisRoutes(adminRouter, adminAnalysisHandler,
		platformCfg)
	admin.SetupAdminTicketRoutes(adminRouter, adminTicketHandler)
	admin.SetupAdminMetricsRoutes(adminRouter, adminMetricsHandler)
	admin.SetupAdminAuditRoutes(adminRouter, adminAuditHandler)
	admin.SetupAdminEmailRoutes(adminRouter, adminEmailHandler)
	admin.SetupAdminElapsedTimeRoutes(adminRouter, adminElapsedTimeHandler)

	srv := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.Port),
		Handler:           r,
		ReadTimeout:       15 * time.Minute,
		WriteTimeout:      15 * time.Minute,
		IdleTimeout:       5 * time.Minute,
		ReadHeaderTimeout: 1 * time.Minute,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil &&
			!errors.Is(err, http.ErrServerClosed) {
			logging.FileLogger.Fatal("API execution failed.",
				zap.Error(err))
		}
	}()

	logging.FileLogger.Info("Starting CABGen API...",
		zap.String("addr", srv.Addr))

	<-ctx.Done()

	logging.FileLogger.Info("Shutdown signal received, gracefully stopping API...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(),
		15*time.Minute)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logging.FileLogger.Error("API graceful shutdown failed.",
			zap.Error(err))
	}
}
