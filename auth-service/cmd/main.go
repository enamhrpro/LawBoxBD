package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"auth-service/internal/config"
	"auth-service/internal/controller"
	"auth-service/internal/repository"
	"auth-service/internal/router"
	"auth-service/internal/service"
	jwtpkg "auth-service/pkg/jwt"
	"auth-service/pkg/logger"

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

	jwtSvc := jwtpkg.NewService(cfg.JWT.Secret, cfg.JWT.ExpireHours)
	userRepo := repository.NewUserRepository(db)
	authSvc := service.NewAuthService(userRepo, jwtSvc)
	authCtrl := controller.NewAuthController(authSvc, appLogger)

	r := router.Setup(authCtrl, jwtSvc)

	addr := fmt.Sprintf(":%s", cfg.Server.Port)
	appLogger.Info("server starting", zap.String("addr", addr), zap.String("env", cfg.AppEnv))

	if err := r.Run(addr); err != nil {
		appLogger.Fatal("server exited with error", zap.Error(err))
	}
}
