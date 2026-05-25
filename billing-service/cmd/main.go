package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"billing-service/internal/config"
	"billing-service/internal/controller"
	"billing-service/internal/db"
	"billing-service/internal/middleware"
	"billing-service/internal/payment"
	"billing-service/internal/repository"
	"billing-service/internal/router"
	"billing-service/internal/service"
	jwtpkg "billing-service/pkg/jwt"
	"billing-service/pkg/logger"

	_ "github.com/lib/pq"
	"go.uber.org/zap"
)

// suppress unused import for middleware (used in router package)
var _ = middleware.Authenticate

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

	// Payment providers
	stripeProvider := payment.NewStripeProvider(cfg.Stripe.SecretKey, cfg.Stripe.WebhookSecret)
	localProvider := payment.NewLocalProvider()
	providerRegistry := payment.NewRegistry(stripeProvider, localProvider)

	jwtSvc := jwtpkg.NewService(cfg.JWT.Secret)

	// Repository factories (accept db.Querier → TX-aware)
	newInvoiceRepo := func(q db.Querier) repository.InvoiceRepository {
		return repository.NewInvoiceRepository(q)
	}
	newPaymentRepo := func(q db.Querier) repository.PaymentRepository {
		return repository.NewPaymentRepository(q)
	}

	subRepo := repository.NewSubscriptionRepository(database)
	subPayRepo := repository.NewSubPaymentRepository(database)
	paymentRepo := repository.NewPaymentRepository(database)
	platformRepo := repository.NewPlatformEntryRepository(database)
	planFeatureRepo := repository.NewPlanFeatureRepository(database)

	// Services
	invoiceSvc := service.NewInvoiceService(database, newInvoiceRepo, newPaymentRepo, providerRegistry)
	subscriptionSvc := service.NewSubscriptionService(subRepo, subPayRepo)
	platformSvc := service.NewPlatformService(platformRepo)
	planFeatureSvc := service.NewPlanFeatureService(planFeatureRepo)

	// Controllers
	invoiceCtrl := controller.NewInvoiceController(invoiceSvc, appLogger)
	subCtrl := controller.NewSubscriptionController(subscriptionSvc, appLogger)
	webhookCtrl := controller.NewWebhookController(stripeProvider, paymentRepo, appLogger)
	platformCtrl := controller.NewPlatformController(platformSvc, appLogger)
	planCtrl := controller.NewPlanFeatureController(planFeatureSvc, appLogger)

	r := router.Setup(invoiceCtrl, subCtrl, webhookCtrl, platformCtrl, planCtrl, jwtSvc)

	addr := fmt.Sprintf(":%s", cfg.Server.Port)
	appLogger.Info("billing service starting", zap.String("addr", addr), zap.String("env", cfg.AppEnv))

	if err := r.Run(addr); err != nil {
		appLogger.Fatal("server exited", zap.Error(err))
	}
}
