package integration_test

import (
	"context"
	"net"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"

	"github.com/tolik-tachyon/AP2_Final/fandom-service/internal/domain"
	"github.com/tolik-tachyon/AP2_Final/fandom-service/internal/grpc/handler"
	uc "github.com/tolik-tachyon/AP2_Final/fandom-service/internal/usecase"
	pb "github.com/tolik-tachyon/fandom-proto-generated/fandompb"
)

const bufSize = 1024 * 1024

// ── In-memory fakes ───────────────────────────────────────────────────────────

type inMemFandomRepo struct {
	store map[string]*domain.Fandom
}

func newInMemFandomRepo() *inMemFandomRepo {
	return &inMemFandomRepo{store: make(map[string]*domain.Fandom)}
}
func (r *inMemFandomRepo) Create(_ context.Context, f *domain.Fandom) error {
	r.store[f.ID] = f
	return nil
}
func (r *inMemFandomRepo) GetByID(_ context.Context, id string) (*domain.Fandom, error) {
	f, ok := r.store[id]
	if !ok {
		return nil, assert.AnError
	}
	return f, nil
}
func (r *inMemFandomRepo) List(_ context.Context, _, _ int) ([]*domain.Fandom, int, error) {
	var out []*domain.Fandom
	for _, f := range r.store {
		out = append(out, f)
	}
	return out, len(out), nil
}
func (r *inMemFandomRepo) Update(_ context.Context, f *domain.Fandom) error {
	r.store[f.ID] = f
	return nil
}
func (r *inMemFandomRepo) Delete(_ context.Context, id string) error {
	delete(r.store, id)
	return nil
}

type noopCache struct{}

func (noopCache) Set(_ context.Context, _ string, _ any, _ int) error { return nil }
func (noopCache) Get(_ context.Context, _ string, _ any) error        { return assert.AnError }
func (noopCache) Delete(_ context.Context, _ string) error            { return nil }

type noopPublisher struct{}

func (noopPublisher) Publish(_ string, _ any) error { return nil }

// ── Test setup ────────────────────────────────────────────────────────────────

func setupTestServer(t *testing.T) pb.FandomServiceClient {
	t.Helper()
	lis := bufconn.Listen(bufSize)

	fandomRepo := newInMemFandomRepo()
	fandomUC := uc.NewFandomUsecase(fandomRepo, noopCache{}, noopPublisher{})
	threadUC := uc.NewThreadUsecase(nil, noopPublisher{})
	msgUC := uc.NewMessageUsecase(nil, noopPublisher{})
	groupUC := uc.NewGroupUsecase(nil, nil, nil, nil, noopPublisher{})

	h := handler.NewFandomHandler(fandomUC, threadUC, msgUC, groupUC)

	srv := grpc.NewServer()
	pb.RegisterFandomServiceServer(srv, h)

	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)

	conn, err := grpc.DialContext(context.Background(), "bufnet",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return lis.DialContext(ctx)
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	require.NoError(t, err)
	t.Cleanup(func() { conn.Close() })

	return pb.NewFandomServiceClient(conn)
}

// ── Tests ─────────────────────────────────────────────────────────────────────

func TestIntegration_CreateAndGetFandom(t *testing.T) {
	client := setupTestServer(t)
	ctx := context.Background()

	// Create
	createResp, err := client.CreateFandom(ctx, &pb.CreateFandomRequest{
		Name:        "Attack on Titan",
		Description: "Survey Corps fans",
		OwnerId:     "user-abc",
	})
	require.NoError(t, err)
	require.NotNil(t, createResp.Fandom)
	assert.Equal(t, "Attack on Titan", createResp.Fandom.Name)
	assert.False(t, createResp.Fandom.Approved)

	// Get
	getResp, err := client.GetFandom(ctx, &pb.GetFandomRequest{Id: createResp.Fandom.Id})
	require.NoError(t, err)
	assert.Equal(t, createResp.Fandom.Id, getResp.Fandom.Id)
}

func TestIntegration_UpdateFandom(t *testing.T) {
	client := setupTestServer(t)
	ctx := context.Background()

	cr, err := client.CreateFandom(ctx, &pb.CreateFandomRequest{
		Name: "Old Name", OwnerId: "user-1",
	})
	require.NoError(t, err)

	upd, err := client.UpdateFandom(ctx, &pb.UpdateFandomRequest{
		Id: cr.Fandom.Id, Name: "New Name",
	})
	require.NoError(t, err)
	assert.Equal(t, "New Name", upd.Fandom.Name)
}

func TestIntegration_DeleteFandom(t *testing.T) {
	client := setupTestServer(t)
	ctx := context.Background()

	cr, err := client.CreateFandom(ctx, &pb.CreateFandomRequest{
		Name: "To Delete", OwnerId: "user-1",
	})
	require.NoError(t, err)

	del, err := client.DeleteFandom(ctx, &pb.DeleteFandomRequest{Id: cr.Fandom.Id})
	require.NoError(t, err)
	assert.True(t, del.Success)

	// Should not be found anymore
	_, err = client.GetFandom(ctx, &pb.GetFandomRequest{Id: cr.Fandom.Id})
	assert.Error(t, err)
}

func TestIntegration_ListFandoms(t *testing.T) {
	client := setupTestServer(t)
	ctx := context.Background()

	for _, name := range []string{"Fandom A", "Fandom B", "Fandom C"} {
		_, err := client.CreateFandom(ctx, &pb.CreateFandomRequest{Name: name, OwnerId: "user-1"})
		require.NoError(t, err)
	}

	resp, err := client.ListFandoms(ctx, &pb.ListFandomsRequest{Page: 1, Limit: 10})
	require.NoError(t, err)
	assert.GreaterOrEqual(t, int(resp.Total), 3)
}
