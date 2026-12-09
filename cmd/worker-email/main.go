package main

import (
	"context"
	"log"

	"github.com/CABGenOrg/cabgen_backend/internal/config"
	"github.com/CABGenOrg/cabgen_backend/internal/container"
	"github.com/CABGenOrg/cabgen_backend/internal/db"
	"github.com/CABGenOrg/cabgen_backend/internal/logging"
	"github.com/CABGenOrg/cabgen_backend/internal/queue"
	"github.com/CABGenOrg/cabgen_backend/internal/queue/tasks"
	"github.com/CABGenOrg/cabgen_backend/internal/queue/workers"
	"github.com/CABGenOrg/cabgen_backend/internal/translation"
	"github.com/hibiken/asynq"
	"go.uber.org/zap"
)

func main() {
	// Load env
	if err := config.LoadEnvVariables(""); err != nil {
		log.Fatal(err)
	}

	// Setup database
	mainDriver := "postgres"
	mainDSN := config.DatabaseConnectionString

	mainDB, err := db.NewDatabase(context.Background(), mainDriver, mainDSN)
	if err != nil {
		log.Fatal(err)
	}

	// Load translations
	translation.LoadTranslation()

	// Logs
	if err := logging.SetupLoggers("./logs/worker-email.log"); err != nil {
		log.Fatal(err)
	}
	defer logging.FileLogger.Sync()

	// Email Service
	emailSvc := container.BuildEmailService(mainDB, logging.FileLogger)

	// Handler
	emailHandler := workers.NewEmailTaskHandler(emailSvc, logging.FileLogger)

	// Mux
	mux := asynq.NewServeMux()
	mux.Handle(tasks.TaskTypeAdminAlertEmail, emailHandler)
	mux.Handle(tasks.TaskTypeWelcomeEmail, emailHandler)
	mux.Handle(tasks.TaskTypeAnalysisDoneEmail, emailHandler)
	mux.Handle(tasks.TaskTypeAdminTicketEmail, emailHandler)
	mux.Handle(tasks.TaskTypeFinishedTicketEmail, emailHandler)
	mux.Handle(tasks.TaskTypePasswordResetEmail, emailHandler)
	mux.Handle(tasks.TaskTypeUserDeletedEmail, emailHandler)
	mux.Handle(tasks.TaskTypeEmailUpdateConfirmation, emailHandler)
	mux.Handle(tasks.TaskTypeCustomEmail, emailHandler)
	mux.Handle(tasks.TaskTypeDirectEmail, emailHandler)

	// Redis
	redisOpt := asynq.RedisClientOpt{Addr: config.RedisURL}
	srv := asynq.NewServer(
		redisOpt,
		asynq.Config{
			Concurrency: 10,
			Queues: map[string]int{
				tasks.QueueEmail: 1,
			},
			Logger: logging.FileLogger.Sugar(),
		},
	)

	logging.FileLogger.Info("Starting CABGen Email Worker...",
		zap.String("redis_addr", config.RedisURL),
		zap.Int("concurrency", 10),
	)

	queue.RunServerWithGracefulShutdown(srv, mux, logging.FileLogger)
}
