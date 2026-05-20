package integration_test

import (
	"context"
	"net"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	grpchandler "github.com/tolik-tachyon/AP2_Final/user-service/internal/grpc/handler"
	pgRepo "github.com/tolik-tachyon/AP2_Final/user-service/internal/repository/postgres"
	"github.com/tolik-tachyon/AP2_Final/user-service/internal/usecase"
	pb "github.com/tolik-tachyon/AP2_Final/user-service/proto/userpb"
)

type testEnv struct {
	client    pb.UserServiceClient
	conn      *grpc.ClientConn
	emailStub *stubEmail
}

func setupTestEnv(t *testing.T) *testEnv {
	t.Helper()
	ctx := context.Background()

	dsn := os.Getenv("TEST_POSTGRES_DSN")
	if dsn == "" {
		dsn = "postgres://postgres:postgres@localhost:5432/user_db?sslmode=disable"
	}

	db, err := pgRepo.Connect(dsn)
	require.NoError(t, err)
	err = pgRepo.RunMigrations(dsn, "../../migrations")
	require.NoError(t, err)

	_, err = db.Exec(ctx, `TRUNCATE TABLE registrations, login_sessions, users RESTART IDENTITY CASCADE`)
	require.NoError(t, err)

	userRepo  := pgRepo.NewUserRepo(db)
	sessRepo  := pgRepo.NewSessionRepo(db)
	regRepo   := pgRepo.NewRegistrationRepo(db)
	emailStub := &stubEmail{}
	pub       := &stubPublisher{}

	authUC := usecase.NewAuthUsecase(userRepo, sessRepo, regRepo, emailStub, pub, "integration-secret", 72)
	userUC := usecase.NewUserUsecase(userRepo, pub)

	lis, err := net.Listen("tcp", ":0")
	require.NoError(t, err)

	srv := grpc.NewServer()
	pb.RegisterUserServiceServer(srv, grpchandler.NewUserHandler(authUC, userUC))
	go srv.Serve(lis)

	conn, err := grpc.NewClient(lis.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	require.NoError(t, err)

	t.Cleanup(func() {
		conn.Close()
		srv.Stop()
		db.Close()
	})

	return &testEnv{client: pb.NewUserServiceClient(conn), conn: conn, emailStub: emailStub}
}

type stubEmail struct{ lastToken string }

func (s *stubEmail) SendVerification(to, username, token string) error {
	s.lastToken = token
	return nil
}

type stubPublisher struct{}

func (s *stubPublisher) PublishUserRegistered(userID, email string) error { return nil }
func (s *stubPublisher) PublishUserDeleted(userID string) error           { return nil }
func (s *stubPublisher) Close()                                           {}

func (e *testEnv) captureToken(emailAddr, username, password string, t *testing.T) string {
	t.Helper()
	_, err := e.client.Register(context.Background(), &pb.RegisterRequest{
		Email: emailAddr, Username: username, Password: password,
	})
	require.NoError(t, err)
	token := e.emailStub.lastToken
	require.NotEmpty(t, token, "verification token not captured")
	return token
}

func (e *testEnv) registerVerifyLogin(emailAddr, username, password string, t *testing.T) string {
	t.Helper()
	ctx := context.Background()
	token := e.captureToken(emailAddr, username, password, t)
	_, err := e.client.VerifyEmail(ctx, &pb.VerifyEmailRequest{Token: token})
	require.NoError(t, err)
	resp, err := e.client.Login(ctx, &pb.LoginRequest{Email: emailAddr, Password: password})
	require.NoError(t, err)
	return resp.Session.Token
}
