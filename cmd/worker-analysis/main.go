package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

	"github.com/CABGenOrg/cabgen_backend/internal/config"
	"github.com/CABGenOrg/cabgen_backend/internal/container"
	"github.com/CABGenOrg/cabgen_backend/internal/db"
	"github.com/CABGenOrg/cabgen_backend/internal/logging"
	"github.com/CABGenOrg/cabgen_backend/internal/models"
	"github.com/CABGenOrg/cabgen_backend/internal/pipeline"
	"github.com/CABGenOrg/cabgen_backend/internal/queue"
	"github.com/CABGenOrg/cabgen_backend/internal/queue/tasks"
	"github.com/CABGenOrg/cabgen_backend/internal/queue/workers"
	"github.com/CABGenOrg/cabgen_backend/internal/services"
	"github.com/CABGenOrg/cabgen_backend/internal/utils"
	"github.com/google/uuid"
	"github.com/hibiken/asynq"
	"go.uber.org/zap"
)

func main() {
	// Load env
	cfg, err := config.LoadEnvVariables("")
	if err != nil {
		log.Fatal(err)
	}
	rootDir := cfg.AppRoot

	// Fail fast: refuse to start without all DB paths configured.
	// In dev, only log — mounts may be empty on purpose.
	inDev := cfg.Environment == "dev" || cfg.Environment == ""
	dbPaths := []struct{ name, path string }{
		{"RESFINDER_DB_PATH", cfg.ResfinderDBPath},
		{"KRAKEN_DB_PATH", cfg.KrakenDBPath},
		{"BAKTA_DB_PATH", cfg.BaktaDBPath},
		{"CHECKM_DATA_PATH", cfg.CheckMDataPath},
		{"FASTANI_PATH", cfg.FastaniPath},
		{"POLI_DB_PSEUDO", cfg.PoliDbPseudo},
		{"POLI_DB_KLEB", cfg.PoliDbKleb},
		{"POLI_DB_ENTERO", cfg.PoliDbEntero},
		{"POLI_DB_ACINETO", cfg.PoliDbAcineto},
		{"OTHER_DB_PSEUDO", cfg.OtherDbPseudo},
		{"OTHER_DB_KLEB", cfg.OtherDbKleb},
		{"OTHER_DB_ENTERO", cfg.OtherDbEntero},
		{"OTHER_DB_ACINETO", cfg.OtherDbAcineto},
		{"FASTANI_LIST_KLEB", cfg.FastaniListKleb},
		{"FASTANI_LIST_ENTERO", cfg.FastaniListEntero},
		{"FASTANI_LIST_ACINETO", cfg.FastaniListAcineto},
	}

	missing := 0
	for _, db := range dbPaths {
		err := utils.ValidateDBPath(db.path)
		if err == nil {
			continue
		}
		missing++
		msg := fmt.Sprintf("%s: %v", db.name, err)
		if inDev {
			log.Printf("WARNING: %s", msg)
			continue
		}
		log.Fatal(msg)
	}

	if inDev && missing > 0 {
		log.Printf("WARNING: started in dev with %d of %d DB paths invalid; "+
			"analyses using them will fail",
			missing, len(dbPaths))
	}

	// Setup database
	mainDriver := "postgres"
	mainDSN := cfg.DatabaseConnectionString

	mainDB, err := db.NewDatabase(context.Background(), mainDriver, mainDSN)
	if err != nil {
		log.Fatal(err)
	}

	// Logs
	if err := logging.SetupLoggers("./logs/worker-analysis.log"); err != nil {
		log.Fatal(err)
	}
	defer logging.FileLogger.Sync()

	// Asynq Client
	asynqClient, err := queue.NewAsynqClient(cfg.RedisURL)
	if err != nil {
		log.Fatal(err)
	}

	// One async dependency for the runner (enqueue/delete)
	asynqInspector, err := queue.NewAsynqInspector(cfg.RedisURL)
	if err != nil {
		log.Fatal(err)
	}
	taskQueue := queue.NewTaskQueue(asynqClient, asynqInspector)

	// Analysis Runner Service
	toolsConfig := pipeline.ToolsConfig{
		FastQCPath:         cfg.FastQCPath,
		UnicyclerPath:      cfg.UnicyclerPath,
		SpadesPath:         cfg.SpadesPath,
		CheckMPath:         cfg.CheckMPath,
		CheckMDataPath:     cfg.CheckMDataPath,
		Kraken2Path:        cfg.Kraken2Path,
		KrakenDBPath:       cfg.KrakenDBPath,
		BaktaDBPath:        cfg.BaktaDBPath,
		FastANIPath:        cfg.FastaniPath,
		AbricatePath:       cfg.AbricatePath,
		MLSTPath:           cfg.MlstPath,
		ResfinderDBPath:    cfg.ResfinderDBPath,
		PoliDbPseudo:       cfg.PoliDbPseudo,
		PoliDbKleb:         cfg.PoliDbKleb,
		PoliDbEntero:       cfg.PoliDbEntero,
		PoliDbAcineto:      cfg.PoliDbAcineto,
		OtherDbPseudo:      cfg.OtherDbPseudo,
		OtherDbKleb:        cfg.OtherDbKleb,
		OtherDbEntero:      cfg.OtherDbEntero,
		OtherDbAcineto:     cfg.OtherDbAcineto,
		FastaniListKleb:    cfg.FastaniListKleb,
		FastaniListEntero:  cfg.FastaniListEntero,
		FastaniListAcineto: cfg.FastaniListAcineto,
	}
	analysisRunnerSvc := container.BuildAnalysisRunnerService(
		mainDB, toolsConfig, taskQueue, services.AnalysisRunnerConfig{
			RootDir:             rootDir,
			AnalysisConcurrency: cfg.AnalysisConcurrency,
		}, logging.FileLogger,
	)

	// Handler
	analysisHandler := workers.NewAnalysisTaskHandler(analysisRunnerSvc,
		logging.FileLogger)

	// Mux
	mux := asynq.NewServeMux()
	mux.Handle(tasks.TaskTypeAnalysisProcess, analysisHandler)

	recoverOrphanedAnalyses(mainDB.DB(), logging.FileLogger)

	// Redis
	redisOpt := asynq.RedisClientOpt{Addr: cfg.RedisURL}
	srv := asynq.NewServer(
		redisOpt,
		asynq.Config{
			Concurrency: cfg.AnalysisConcurrency,
			Queues: map[string]int{
				tasks.QueueAnalysis: 1,
			},
			Logger: logging.FileLogger.Sugar(),
		},
	)

	logging.FileLogger.Info("Starting CABGen Analysis Worker...",
		zap.String("redis_addr", cfg.RedisURL),
		zap.Int("concurrency", cfg.AnalysisConcurrency))

	queue.RunServerWithGracefulShutdown(srv, mux, logging.FileLogger)
}

func recoverOrphanedAnalyses(sqlDB *sql.DB, logger *zap.Logger) {
	ctx := context.Background()
	cutoff := time.Now().Add(-30 * time.Minute)

	rows, err := sqlDB.QueryContext(ctx,
		`UPDATE analyses
		 SET status = $1, started_at = NULL, step = '', updated_at = NOW()
		 WHERE status = $2 AND started_at < $3
		 RETURNING id`,
		models.AnalysisStatusPending, models.AnalysisStatusRunning, cutoff)
	if err != nil {
		logger.Error("Failed to recover orphaned analyses",
			zap.Error(err))
		return
	}
	defer rows.Close()

	for rows.Next() {
		var analysisID uuid.UUID
		if err := rows.Scan(&analysisID); err != nil {
			logger.Error("Failed to scan recovered analysis ID",
				zap.Error(err))
			continue
		}

		logger.Info("Recovered orphaned analysis",
			zap.String("analysis_id", analysisID.String()))
	}

	if err := rows.Err(); err != nil {
		logger.Error("Failed iterating recovered orphaned analyses",
			zap.Error(err))
	}
}
