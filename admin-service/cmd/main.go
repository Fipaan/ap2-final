package main

import (
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"

	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	"github.com/tolik-tachyon/AP2_Final/admin-service/internal/cache"
	"github.com/tolik-tachyon/AP2_Final/admin-service/internal/config"
	grpchandler "github.com/tolik-tachyon/AP2_Final/admin-service/internal/grpc/handler"
	"github.com/tolik-tachyon/AP2_Final/admin-service/internal/logger"
	"github.com/tolik-tachyon/AP2_Final/admin-service/internal/middleware"
	natsbus "github.com/tolik-tachyon/AP2_Final/admin-service/internal/nats"
	pgRepo "github.com/tolik-tachyon/AP2_Final/admin-service/internal/repository/postgres"
	"github.com/tolik-tachyon/AP2_Final/admin-service/internal/usecase"
	pb "github.com/tolik-tachyon/AP2_Final/admin-service/proto/adminpb"
)

func main() {
	// ── Config ────────────────────────────────────────────────────────────────
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "config: %v\n", err)
		os.Exit(1)
	}

	// ── Logger ────────────────────────────────────────────────────────────────
	log, err := logger.New(os.Getenv("LOG_LEVEL"))
	if err != nil {
		fmt.Fprintf(os.Stderr, "logger: %v\n", err)
		os.Exit(1)
	}
	defer log.Sync()

	// ── Postgres ──────────────────────────────────────────────────────────────
	db, err := pgRepo.Connect(cfg.Postgres.DSN)
	if err != nil {
		log.Fatal("postgres connect", zap.Error(err))
	}
	if err := pgRepo.RunMigrations(cfg.Postgres.DSN, "migrations"); err != nil {
		log.Fatal("migrations", zap.Error(err))
	}
	log.Info("postgres connected and migrated")

	// ── Redis ─────────────────────────────────────────────────────────────────
	_ = cache.NewRedisCache(cfg.Redis.Addr, cfg.Redis.Password, cfg.Redis.DB)

	// ── NATS ──────────────────────────────────────────────────────────────────
	pub, err := natsbus.NewPublisher(cfg.NATS.URL)
	if err != nil {
		log.Fatal("nats publisher", zap.Error(err))
	}
	defer pub.Close()

	// ── Repositories ──────────────────────────────────────────────────────────
	adminRepo    := pgRepo.NewAdminRepo(db)
	sessRepo     := pgRepo.NewSessionRepo(db)
	approvalRepo := pgRepo.NewFandomApprovalRepo(db)
	modRepo      := pgRepo.NewModerationRepo(db)

	// ── Usecases ──────────────────────────────────────────────────────────────
	authUC       := usecase.NewAdminAuthUsecase(adminRepo, sessRepo, cfg.JWT.Secret, cfg.JWT.ExpireHours)
	adminUC      := usecase.NewAdminUsecase(adminRepo)
	approvalUC   := usecase.NewFandomApprovalUsecase(approvalRepo, pub)
	moderationUC := usecase.NewModerationUsecase(modRepo, pub)

	// ── gRPC ──────────────────────────────────────────────────────────────────
	interceptor := middleware.ChainUnary(
		middleware.RecoveryInterceptor(log),
		middleware.RequestIDInterceptor(),
		middleware.LoggingInterceptor(log),
	)

	srv := grpc.NewServer(grpc.UnaryInterceptor(interceptor))
	pb.RegisterAdminServiceServer(srv, grpchandler.NewAdminHandler(authUC, adminUC, approvalUC, moderationUC))
	reflection.Register(srv)

	lis, err := net.Listen("tcp", ":"+cfg.GRPC.Port)
	if err != nil {
		log.Fatal("listen", zap.Error(err))
	}

	go func() {
		log.Info("admin-service gRPC started", zap.String("port", cfg.GRPC.Port))
		if err := srv.Serve(lis); err != nil {
			log.Fatal("serve", zap.Error(err))
		}
	}()

	// ── Graceful shutdown ─────────────────────────────────────────────────────
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("shutting down...")
	srv.GracefulStop()
	db.Close()
	log.Info("stopped")
}
