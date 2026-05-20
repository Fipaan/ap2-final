package grpchandler

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/tolik-tachyon/AP2_Final/user-service/internal/domain"
	pb "github.com/tolik-tachyon/AP2_Final/user-service/proto/userpb"
)

type UserHandler struct {
	pb.UnimplementedUserServiceServer
	authUC domain.AuthUsecase
	userUC domain.UserUsecase
}

func NewUserHandler(authUC domain.AuthUsecase, userUC domain.UserUsecase) *UserHandler {
	return &UserHandler{authUC: authUC, userUC: userUC}
}

// ── Auth ──────────────────────────────────────────────────────────────────────

func (h *UserHandler) Register(ctx context.Context, req *pb.RegisterRequest) (*pb.RegisterResponse, error) {
	if err := h.authUC.Register(ctx, req.Email, req.Username, req.Password); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, err.Error())
	}
	return &pb.RegisterResponse{Message: "verification email sent"}, nil
}

func (h *UserHandler) VerifyEmail(ctx context.Context, req *pb.VerifyEmailRequest) (*pb.VerifyEmailResponse, error) {
	if err := h.authUC.VerifyEmail(ctx, req.Token); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, err.Error())
	}
	return &pb.VerifyEmailResponse{Message: "email verified"}, nil
}

func (h *UserHandler) Login(ctx context.Context, req *pb.LoginRequest) (*pb.LoginResponse, error) {
	sess, err := h.authUC.Login(ctx, req.Email, req.Password)
	if err != nil {
		return nil, status.Errorf(codes.Unauthenticated, err.Error())
	}
	return &pb.LoginResponse{Session: &pb.LoginSession{
		Id:        sess.ID,
		UserId:    sess.UserID,
		Token:     sess.Token,
		ExpiresAt: sess.ExpiresAt.String(),
	}}, nil
}

func (h *UserHandler) Logout(ctx context.Context, req *pb.LogoutRequest) (*pb.LogoutResponse, error) {
	if err := h.authUC.Logout(ctx, req.Token); err != nil {
		return nil, status.Errorf(codes.NotFound, err.Error())
	}
	return &pb.LogoutResponse{Message: "logged out"}, nil
}

func (h *UserHandler) ValidateToken(ctx context.Context, req *pb.ValidateTokenRequest) (*pb.ValidateTokenResponse, error) {
	user, err := h.authUC.ValidateToken(ctx, req.Token)
	if err != nil {
		return nil, status.Errorf(codes.Unauthenticated, err.Error())
	}
	return &pb.ValidateTokenResponse{User: domainUserToPb(user)}, nil
}

// ── User CRUD ─────────────────────────────────────────────────────────────────

func (h *UserHandler) GetUser(ctx context.Context, req *pb.GetUserRequest) (*pb.GetUserResponse, error) {
	user, err := h.userUC.GetUser(ctx, req.Id)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, err.Error())
	}
	return &pb.GetUserResponse{User: domainUserToPb(user)}, nil
}

func (h *UserHandler) UpdateUser(ctx context.Context, req *pb.UpdateUserRequest) (*pb.UpdateUserResponse, error) {
	user, err := h.userUC.GetUser(ctx, req.Id)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, err.Error())
	}
	if req.Username != "" {
		user.Username = req.Username
	}
	if req.Email != "" {
		user.Email = req.Email
	}
	if err := h.userUC.UpdateUser(ctx, user); err != nil {
		return nil, status.Errorf(codes.Internal, err.Error())
	}
	return &pb.UpdateUserResponse{User: domainUserToPb(user)}, nil
}

func (h *UserHandler) DeleteUser(ctx context.Context, req *pb.DeleteUserRequest) (*pb.DeleteUserResponse, error) {
	if err := h.userUC.DeleteUser(ctx, req.Id); err != nil {
		return nil, status.Errorf(codes.Internal, err.Error())
	}
	return &pb.DeleteUserResponse{Message: "user deleted"}, nil
}

func (h *UserHandler) ListUsers(ctx context.Context, req *pb.ListUsersRequest) (*pb.ListUsersResponse, error) {
	users, err := h.userUC.ListUsers(ctx, int(req.Limit), int(req.Offset))
	if err != nil {
		return nil, status.Errorf(codes.Internal, err.Error())
	}
	var pbUsers []*pb.User
	for _, u := range users {
		pbUsers = append(pbUsers, domainUserToPb(u))
	}
	return &pb.ListUsersResponse{Users: pbUsers}, nil
}

func (h *UserHandler) GetUserByUsername(ctx context.Context, req *pb.GetUserByUsernameRequest) (*pb.GetUserByUsernameResponse, error) {
	user, err := h.userUC.GetUserByUsername(ctx, req.Username)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, err.Error())
	}
	return &pb.GetUserByUsernameResponse{User: domainUserToPb(user)}, nil
}

// ── specific ───────────────────────────────────────────────────────────────────

func (h *UserHandler) GetUserByEmail(ctx context.Context, req *pb.GetUserByEmailRequest) (*pb.GetUserByEmailResponse, error) {
	user, err := h.userUC.GetUserByEmail(ctx, req.Email)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, err.Error())
	}
	return &pb.GetUserByEmailResponse{User: domainUserToPb(user)}, nil
}

func (h *UserHandler) ResendVerification(ctx context.Context, req *pb.ResendVerificationRequest) (*pb.ResendVerificationResponse, error) {
	if err := h.authUC.ResendVerification(ctx, req.Email); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, err.Error())
	}
	return &pb.ResendVerificationResponse{Message: "verification email sent"}, nil
}

// ── helpers ───────────────────────────────────────────────────────────────────

func domainUserToPb(u *domain.User) *pb.User {
	return &pb.User{
		Id:         u.ID,
		Username:   u.Username,
		Email:      u.Email,
		IsVerified: u.IsVerified,
		CreatedAt:  u.CreatedAt.String(),
	}
}
