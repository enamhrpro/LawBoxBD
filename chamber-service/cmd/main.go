package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"chamber-service/internal/config"
	"chamber-service/internal/controller"
	"chamber-service/internal/repository"
	"chamber-service/internal/router"
	"chamber-service/internal/service"
	jwtpkg "chamber-service/pkg/jwt"
	"chamber-service/pkg/logger"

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

	db, err := sql.Open("postgres", cfg.Database.DSN())
	if err != nil {
		appLogger.Fatal("failed to open database", zap.Error(err))
	}
	defer db.Close()

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)

	if err := db.Ping(); err != nil {
		appLogger.Fatal("database ping failed", zap.Error(err))
	}
	appLogger.Info("database connected", zap.String("host", cfg.Database.Host))

	// Wire dependencies
	jwtSvc := jwtpkg.NewService(cfg.JWT.Secret)

	chamberRepo := repository.NewChamberRepository(db)
	userRepo := repository.NewUserRepository(db)

	chamberSvc := service.NewChamberService(chamberRepo, userRepo, cfg.AuthServiceURL, cfg.BillingServiceURL)
	userSvc := service.NewUserService(userRepo, chamberRepo, cfg.AuthServiceURL)

	chamberCtrl := controller.NewChamberController(chamberSvc, appLogger)
	userCtrl := controller.NewUserController(userSvc, appLogger)

	r := router.Setup(chamberCtrl, userCtrl, jwtSvc)

	addr := fmt.Sprintf(":%s", cfg.Server.Port)
	appLogger.Info("server starting", zap.String("addr", addr), zap.String("env", cfg.AppEnv))

	if err := r.Run(addr); err != nil {
		appLogger.Fatal("server exited with error", zap.Error(err))
	}
}
