package grpchandler

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/tolik-tachyon/AP2_Final/admin-service/internal/domain"
	pb "github.com/tolik-tachyon/AP2_Final/admin-service/proto/adminpb"
)

type AdminHandler struct {
	pb.UnimplementedAdminServiceServer
	authUC       domain.AdminAuthUsecase
	adminUC      domain.AdminUsecase
	approvalUC   domain.FandomApprovalUsecase
	moderationUC domain.ModerationUsecase
}

func NewAdminHandler(
	authUC domain.AdminAuthUsecase,
	adminUC domain.AdminUsecase,
	approvalUC domain.FandomApprovalUsecase,
	moderationUC domain.ModerationUsecase,
) *AdminHandler {
	return &AdminHandler{authUC: authUC, adminUC: adminUC, approvalUC: approvalUC, moderationUC: moderationUC}
}

// ── Auth ──────────────────────────────────────────────────────────────────────

func (h *AdminHandler) Login(ctx context.Context, req *pb.LoginRequest) (*pb.LoginResponse, error) {
	sess, err := h.authUC.Login(ctx, req.Email, req.Password)
	if err != nil {
		return nil, status.Errorf(codes.Unauthenticated, err.Error())
	}
	return &pb.LoginResponse{Session: &pb.LoginSession{
		Id: sess.ID, AdminId: sess.AdminID, Token: sess.Token, ExpiresAt: sess.ExpiresAt.String(),
	}}, nil
}

func (h *AdminHandler) Logout(ctx context.Context, req *pb.LogoutRequest) (*pb.LogoutResponse, error) {
	if err := h.authUC.Logout(ctx, req.Token); err != nil {
		return nil, status.Errorf(codes.NotFound, err.Error())
	}
	return &pb.LogoutResponse{Message: "logged out"}, nil
}

func (h *AdminHandler) ValidateToken(ctx context.Context, req *pb.ValidateTokenRequest) (*pb.ValidateTokenResponse, error) {
	admin, err := h.authUC.ValidateToken(ctx, req.Token)
	if err != nil {
		return nil, status.Errorf(codes.Unauthenticated, err.Error())
	}
	return &pb.ValidateTokenResponse{Admin: domainAdminToPb(admin)}, nil
}

// ── Admin CRUD ────────────────────────────────────────────────────────────────

func (h *AdminHandler) CreateAdmin(ctx context.Context, req *pb.CreateAdminRequest) (*pb.CreateAdminResponse, error) {
	admin, err := h.adminUC.CreateAdmin(ctx, req.Email, req.Username, req.Password)
	if err != nil {
		return nil, status.Errorf(codes.Internal, err.Error())
	}
	return &pb.CreateAdminResponse{Admin: domainAdminToPb(admin)}, nil
}

func (h *AdminHandler) GetAdmin(ctx context.Context, req *pb.GetAdminRequest) (*pb.GetAdminResponse, error) {
	admin, err := h.adminUC.GetAdmin(ctx, req.Id)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, err.Error())
	}
	return &pb.GetAdminResponse{Admin: domainAdminToPb(admin)}, nil
}

func (h *AdminHandler) ListAdmins(ctx context.Context, req *pb.ListAdminsRequest) (*pb.ListAdminsResponse, error) {
	admins, err := h.adminUC.ListAdmins(ctx, int(req.Limit), int(req.Offset))
	if err != nil {
		return nil, status.Errorf(codes.Internal, err.Error())
	}
	var pbAdmins []*pb.Admin
	for _, a := range admins {
		pbAdmins = append(pbAdmins, domainAdminToPb(a))
	}
	return &pb.ListAdminsResponse{Admins: pbAdmins}, nil
}

// ── Fandom Approval ───────────────────────────────────────────────────────────

func (h *AdminHandler) ApproveFandom(ctx context.Context, req *pb.ApproveFandomRequest) (*pb.ApproveFandomResponse, error) {
	if err := h.approvalUC.ApproveFandom(ctx, req.FandomId, req.AdminId); err != nil {
		return nil, status.Errorf(codes.Internal, err.Error())
	}
	return &pb.ApproveFandomResponse{Message: "fandom approved"}, nil
}

func (h *AdminHandler) RejectFandom(ctx context.Context, req *pb.RejectFandomRequest) (*pb.RejectFandomResponse, error) {
	if err := h.approvalUC.RejectFandom(ctx, req.FandomId, req.AdminId); err != nil {
		return nil, status.Errorf(codes.Internal, err.Error())
	}
	return &pb.RejectFandomResponse{Message: "fandom rejected"}, nil
}

func (h *AdminHandler) ListApprovals(ctx context.Context, req *pb.ListApprovalsRequest) (*pb.ListApprovalsResponse, error) {
	approvals, err := h.approvalUC.ListApprovals(ctx, int(req.Limit), int(req.Offset))
	if err != nil {
		return nil, status.Errorf(codes.Internal, err.Error())
	}
	var pbApprovals []*pb.FandomApproval
	for _, a := range approvals {
		pbApprovals = append(pbApprovals, &pb.FandomApproval{
			Id: a.ID, FandomId: a.FandomID, AdminId: a.AdminID, Approved: a.Approved, CreatedAt: a.CreatedAt.String(),
		})
	}
	return &pb.ListApprovalsResponse{Approvals: pbApprovals}, nil
}

// ── Moderation ────────────────────────────────────────────────────────────────

func (h *AdminHandler) DeleteUser(ctx context.Context, req *pb.DeleteUserRequest) (*pb.DeleteUserResponse, error) {
	if err := h.moderationUC.DeleteUser(ctx, req.AdminId, req.UserId, req.Reason); err != nil {
		return nil, status.Errorf(codes.Internal, err.Error())
	}
	return &pb.DeleteUserResponse{Message: "user deleted"}, nil
}

func (h *AdminHandler) DeleteMessage(ctx context.Context, req *pb.DeleteMessageRequest) (*pb.DeleteMessageResponse, error) {
	if err := h.moderationUC.DeleteMessage(ctx, req.AdminId, req.MessageId, req.Reason); err != nil {
		return nil, status.Errorf(codes.Internal, err.Error())
	}
	return &pb.DeleteMessageResponse{Message: "message deleted"}, nil
}

func (h *AdminHandler) ListActions(ctx context.Context, req *pb.ListActionsRequest) (*pb.ListActionsResponse, error) {
	actions, err := h.moderationUC.ListActions(ctx, int(req.Limit), int(req.Offset))
	if err != nil {
		return nil, status.Errorf(codes.Internal, err.Error())
	}
	var pbActions []*pb.ModerationAction
	for _, a := range actions {
		pbActions = append(pbActions, &pb.ModerationAction{
			Id: a.ID, AdminId: a.AdminID, TargetType: a.TargetType, TargetId: a.TargetID, Reason: a.Reason, CreatedAt: a.CreatedAt.String(),
		})
	}
	return &pb.ListActionsResponse{Actions: pbActions}, nil
}

func domainAdminToPb(a *domain.Admin) *pb.Admin {
	return &pb.Admin{Id: a.ID, Username: a.Username, Email: a.Email, CreatedAt: a.CreatedAt.String()}
}
