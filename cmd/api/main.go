package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"time"

	authapp "flowchestra/internal/auth/application"
	authevents "flowchestra/internal/auth/infrastructure/events"
	authbcrypt "flowchestra/internal/auth/infrastructure/bcrypt"
	authjwt "flowchestra/internal/auth/infrastructure/jwt"
	authpostgres "flowchestra/internal/auth/infrastructure/postgres"
	authhttp "flowchestra/internal/auth/interfaces/http"
	auditpostgres "flowchestra/internal/platform/audit/postgres"
	platformhttp "flowchestra/internal/platform/http/middleware"
	platformpostgres "flowchestra/internal/platform/postgres"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, envOr("DATABASE_URL", "postgres://flowchestra:flowchestra@localhost:5432/flowchestra?sslmode=disable"))
	if err != nil {
		logger.Error("connect database", slog.Any("error", err))
		os.Exit(1)
	}
	defer pool.Close()

	userRepo := authpostgres.NewUserRepository(pool)
	hasher := authbcrypt.NewHasher(0)
	auditRecorder := auditpostgres.NewRecorder(pool)
	eventDispatcher := authevents.NewSyncDispatcher(logger)
	unitOfWork := platformpostgres.NewUnitOfWork(pool)
	tokenIssuer := authjwt.NewIssuer(envOr("JWT_SECRET", "dev-secret-change-me"), 24*time.Hour)

	registerUC := authapp.NewRegisterUseCase(userRepo, hasher, auditRecorder, eventDispatcher, unitOfWork)
	loginUC := authapp.NewLoginUseCase(userRepo, hasher, tokenIssuer, auditRecorder)
	handler := authhttp.NewHandler(registerUC, loginUC)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	authhttp.RegisterRoutes(mux, handler)

	addr := envOr("HTTP_ADDR", ":8080")
	server := &http.Server{
		Addr: addr,
		Handler: platformhttp.CorrelationID(
			platformhttp.RequestLogger(logger)(mux),
		),
	}

	logger.Info("starting server", slog.String("addr", addr))
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Error("server failed", slog.Any("error", err))
		os.Exit(1)
	}
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
