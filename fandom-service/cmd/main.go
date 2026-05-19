package main

import (
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"

	"go.uber.org/zap"
	"google.golang.org/grpc"

	"github.com/tolik-tachyon/AP2_Final/fandom-service/internal/cache"
	"github.com/tolik-tachyon/AP2_Final/fandom-service/internal/config"
	"github.com/tolik-tachyon/AP2_Final/fandom-service/internal/email"
	grpchandler "github.com/tolik-tachyon/AP2_Final/fandom-service/internal/grpc/handler"
	"github.com/tolik-tachyon/AP2_Final/fandom-service/internal/logger"
	"github.com/tolik-tachyon/AP2_Final/fandom-service/internal/middleware"
	natsbus "github.com/tolik-tachyon/AP2_Final/fandom-service/internal/nats"
	pgRepo "github.com/tolik-tachyon/AP2_Final/fandom-service/internal/repository/postgres"
	"github.com/tolik-tachyon/AP2_Final/fandom-service/internal/usecase"
	pb "github.com/tolik-tachyon/fandom-proto-generated/fandompb"
	"google.golang.org/grpc/reflection"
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

	// ── Redis cache ───────────────────────────────────────────────────────────
	redisCache := cache.NewRedisCache(cfg.Redis.Addr, cfg.Redis.Password, cfg.Redis.DB)

	// ── NATS ──────────────────────────────────────────────────────────────────
	pub, err := natsbus.NewPublisher(cfg.NATS.URL)
	if err != nil {
		log.Fatal("nats publisher", zap.Error(err))
	}
	defer pub.Close()

	sub, err := natsbus.NewSubscriber(cfg.NATS.URL)
	if err != nil {
		log.Fatal("nats subscriber", zap.Error(err))
	}
	defer sub.Close()

	// Listen for approval events from admin-service
	_ = sub.SubscribeFandomApproved(func(fandomID string) {
		log.Info("fandom approved via admin", zap.String("id", fandomID))
		// could update approved=true in DB here
	})

	// ── Email ─────────────────────────────────────────────────────────────────
	emailSender, err := email.NewSender(email.SMTPConfig{
		Host:     cfg.SMTP.Host,
		Port:     cfg.SMTP.Port,
		Username: cfg.SMTP.Username,
		Password: cfg.SMTP.Password,
		From:     cfg.SMTP.From,
		BaseURL:  cfg.SMTP.BaseURL,
	})
	if err != nil {
		log.Fatal("email sender", zap.Error(err))
	}

	// ── Repositories ──────────────────────────────────────────────────────────
	fandomRepo := pgRepo.NewFandomRepo(db)
	threadRepo := pgRepo.NewThreadRepo(db)
	msgRepo := pgRepo.NewMessageRepo(db)
	groupRepo := pgRepo.NewGroupRepo(db)
	memberRepo := pgRepo.NewGroupMemberRepo(db)
	inviteRepo := pgRepo.NewGroupInviteRepo(db)

	// ── Usecases ──────────────────────────────────────────────────────────────
	fandomUC := usecase.NewFandomUsecase(fandomRepo, redisCache, pub)
	threadUC := usecase.NewThreadUsecase(threadRepo, pub)
	msgUC := usecase.NewMessageUsecase(msgRepo, pub)
	groupUC := usecase.NewGroupUsecase(groupRepo, memberRepo, inviteRepo, emailSender, pub)

	// ── gRPC server ───────────────────────────────────────────────────────────
	interceptor := middleware.ChainUnary(
		middleware.RecoveryInterceptor(log),
		middleware.RequestIDInterceptor(),
		middleware.LoggingInterceptor(log),
	)

	srv := grpc.NewServer(grpc.UnaryInterceptor(interceptor))
	pb.RegisterFandomServiceServer(srv, grpchandler.NewFandomHandler(fandomUC, threadUC, msgUC, groupUC))
	reflection.Register(srv)

	lis, err := net.Listen("tcp", ":"+cfg.GRPC.Port)
	if err != nil {
		log.Fatal("listen", zap.Error(err))
	}

	go func() {
		log.Info("fandom-service gRPC started", zap.String("port", cfg.GRPC.Port))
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
