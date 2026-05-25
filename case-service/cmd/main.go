package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"case-service/internal/config"
	"case-service/internal/controller"
	"case-service/internal/db"
	"case-service/internal/repository"
	"case-service/internal/router"
	"case-service/internal/service"
	jwtpkg "case-service/pkg/jwt"
	"case-service/pkg/logger"

	_ "github.com/lib/pq"
	"go.uber.org/zap"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config error: %v", err)
	}

	appLogger, err := logger.New(os.Getenv("APP_ENV"))
	if err != nil {
		log.Fatalf("logger init error: %v", err)
	}
	defer appLogger.Sync() //nolint:errcheck

	database, err := sql.Open("postgres", cfg.Database.DSN())
	if err != nil {
		appLogger.Fatal("failed to open database", zap.Error(err))
	}
	defer database.Close()

	database.SetMaxOpenConns(25)
	database.SetMaxIdleConns(5)

	if err := database.Ping(); err != nil {
		appLogger.Fatal("database ping failed", zap.Error(err))
	}
	appLogger.Info("database connected", zap.String("host", cfg.Database.Host))

	jwtSvc := jwtpkg.NewService(cfg.JWT.Secret)

	// Repository factories — accept db.Querier so they work with both
	// *sql.DB (normal) and *sql.Tx (inside transactions).
	newCaseRepo := func(q db.Querier) repository.CaseRepository {
		return repository.NewCaseRepository(q)
	}
	newHearingRepo := func(q db.Querier) repository.HearingRepository {
		return repository.NewHearingRepository(q)
	}

	// Shared (non-transactional) instances for services that don't need TX
	caseRepo := newCaseRepo(database)
	hearingRepo := newHearingRepo(database)

	caseSvc := service.NewCaseService(caseRepo, hearingRepo)
	hearingSvc := service.NewHearingService(database, newCaseRepo, newHearingRepo)

	caseCtrl := controller.NewCaseController(caseSvc, appLogger)
	hearingCtrl := controller.NewHearingController(hearingSvc, appLogger)

	r := router.Setup(caseCtrl, hearingCtrl, jwtSvc)

	addr := fmt.Sprintf(":%s", cfg.Server.Port)
	appLogger.Info("server starting", zap.String("addr", addr), zap.String("env", cfg.AppEnv))

	if err := r.Run(addr); err != nil {
		appLogger.Fatal("server exited", zap.Error(err))
	}
}
