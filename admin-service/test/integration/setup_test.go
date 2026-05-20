package integration_test

import (
	"context"
	"net"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	grpchandler "github.com/tolik-tachyon/AP2_Final/admin-service/internal/grpc/handler"
	pgRepo "github.com/tolik-tachyon/AP2_Final/admin-service/internal/repository/postgres"
	"github.com/tolik-tachyon/AP2_Final/admin-service/internal/usecase"
	pb "github.com/tolik-tachyon/AP2_Final/admin-service/proto/adminpb"
)

type testEnv struct {
	client pb.AdminServiceClient
	conn   *grpc.ClientConn
}

func setupTestEnv(t *testing.T) *testEnv {
	t.Helper()
	ctx := context.Background()

	dsn := os.Getenv("TEST_POSTGRES_DSN")
	if dsn == "" {
		dsn = "postgres://postgres:postgres@localhost:5432/admin_db?sslmode=disable"
	}

	db, err := pgRepo.Connect(dsn)
	require.NoError(t, err)
	err = pgRepo.RunMigrations(dsn, "../../migrations")
	require.NoError(t, err)

	_, err = db.Exec(ctx, `TRUNCATE TABLE moderation_actions, fandom_approvals, login_sessions, admins RESTART IDENTITY CASCADE`)
	require.NoError(t, err)

	adminRepo    := pgRepo.NewAdminRepo(db)
	sessRepo     := pgRepo.NewSessionRepo(db)
	approvalRepo := pgRepo.NewFandomApprovalRepo(db)
	modRepo      := pgRepo.NewModerationRepo(db)
	pub          := &stubPublisher{}

	authUC       := usecase.NewAdminAuthUsecase(adminRepo, sessRepo, "integration-secret", 72)
	adminUC      := usecase.NewAdminUsecase(adminRepo)
	approvalUC   := usecase.NewFandomApprovalUsecase(approvalRepo, pub)
	moderationUC := usecase.NewModerationUsecase(modRepo, pub)

	lis, err := net.Listen("tcp", ":0")
	require.NoError(t, err)

	srv := grpc.NewServer()
	pb.RegisterAdminServiceServer(srv, grpchandler.NewAdminHandler(authUC, adminUC, approvalUC, moderationUC))
	go srv.Serve(lis)

	conn, err := grpc.NewClient(lis.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	require.NoError(t, err)

	t.Cleanup(func() {
		conn.Close()
		srv.Stop()
		db.Close()
	})

	return &testEnv{client: pb.NewAdminServiceClient(conn), conn: conn}
}

type stubPublisher struct{}

func (s *stubPublisher) PublishFandomApproved(fandomID string) error  { return nil }
func (s *stubPublisher) PublishFandomRejected(fandomID string) error  { return nil }
func (s *stubPublisher) PublishUserDeleted(userID string) error       { return nil }
func (s *stubPublisher) PublishMessageDeleted(messageID string) error { return nil }

func (e *testEnv) createAndLogin(emailAddr, username, password string, t *testing.T) string {
	t.Helper()
	ctx := context.Background()
	_, err := e.client.CreateAdmin(ctx, &pb.CreateAdminRequest{
		Email: emailAddr, Username: username, Password: password,
	})
	require.NoError(t, err)
	resp, err := e.client.Login(ctx, &pb.LoginRequest{Email: emailAddr, Password: password})
	require.NoError(t, err)
	return resp.Session.Token
}
