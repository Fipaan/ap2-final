package handler

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/tolik-tachyon/AP2_Final/fandom-service/internal/domain"
	uc "github.com/tolik-tachyon/AP2_Final/fandom-service/internal/usecase"
	pb "github.com/tolik-tachyon/fandom-proto-generated/fandompb"
)

type FandomHandler struct {
	pb.UnimplementedFandomServiceServer
	fandomUC *uc.FandomUsecase
	threadUC *uc.ThreadUsecase
	msgUC    *uc.MessageUsecase
	groupUC  *uc.GroupUsecase
}

func NewFandomHandler(
	f *uc.FandomUsecase,
	t *uc.ThreadUsecase,
	m *uc.MessageUsecase,
	g *uc.GroupUsecase,
) *FandomHandler {
	return &FandomHandler{fandomUC: f, threadUC: t, msgUC: m, groupUC: g}
}

// ── Fandom ────────────────────────────────────────────────────────────────────

func (h *FandomHandler) CreateFandom(ctx context.Context, req *pb.CreateFandomRequest) (*pb.CreateFandomResponse, error) {
	f, err := h.fandomUC.Create(ctx, req.Name, req.Description, req.ImageUrl, req.OwnerId)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "create fandom: %v", err)
	}
	return &pb.CreateFandomResponse{Fandom: toProtoFandom(f)}, nil
}

func (h *FandomHandler) GetFandom(ctx context.Context, req *pb.GetFandomRequest) (*pb.GetFandomResponse, error) {
	f, err := h.fandomUC.GetByID(ctx, req.Id)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "fandom not found: %v", err)
	}
	return &pb.GetFandomResponse{Fandom: toProtoFandom(f)}, nil
}

func (h *FandomHandler) ListFandoms(ctx context.Context, req *pb.ListFandomsRequest) (*pb.ListFandomsResponse, error) {
	fandoms, total, err := h.fandomUC.List(ctx, int(req.Page), int(req.Limit))
	if err != nil {
		return nil, status.Errorf(codes.Internal, "%v", err)
	}
	pbFandoms := make([]*pb.Fandom, len(fandoms))
	for i, f := range fandoms {
		pbFandoms[i] = toProtoFandom(f)
	}
	return &pb.ListFandomsResponse{Fandoms: pbFandoms, Total: int32(total)}, nil
}

func (h *FandomHandler) UpdateFandom(ctx context.Context, req *pb.UpdateFandomRequest) (*pb.UpdateFandomResponse, error) {
	f, err := h.fandomUC.Update(ctx, req.Id, req.Name, req.Description, req.ImageUrl)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "%v", err)
	}
	return &pb.UpdateFandomResponse{Fandom: toProtoFandom(f)}, nil
}

func (h *FandomHandler) DeleteFandom(ctx context.Context, req *pb.DeleteFandomRequest) (*pb.DeleteFandomResponse, error) {
	if err := h.fandomUC.Delete(ctx, req.Id); err != nil {
		return nil, status.Errorf(codes.Internal, "%v", err)
	}
	return &pb.DeleteFandomResponse{Success: true}, nil
}

// ── Thread ────────────────────────────────────────────────────────────────────

func (h *FandomHandler) CreateThread(ctx context.Context, req *pb.CreateThreadRequest) (*pb.CreateThreadResponse, error) {
	t, err := h.threadUC.Create(ctx, req.FandomId, req.Title, req.AuthorId)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "%v", err)
	}
	return &pb.CreateThreadResponse{Thread: toProtoThread(t)}, nil
}

func (h *FandomHandler) GetThread(ctx context.Context, req *pb.GetThreadRequest) (*pb.GetThreadResponse, error) {
	t, err := h.threadUC.GetByID(ctx, req.Id)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "%v", err)
	}
	return &pb.GetThreadResponse{Thread: toProtoThread(t)}, nil
}

func (h *FandomHandler) ListThreads(ctx context.Context, req *pb.ListThreadsRequest) (*pb.ListThreadsResponse, error) {
	threads, total, err := h.threadUC.ListByFandom(ctx, req.FandomId, int(req.Page), int(req.Limit))
	if err != nil {
		return nil, status.Errorf(codes.Internal, "%v", err)
	}
	pbThreads := make([]*pb.Thread, len(threads))
	for i, t := range threads {
		pbThreads[i] = toProtoThread(t)
	}
	return &pb.ListThreadsResponse{Threads: pbThreads, Total: int32(total)}, nil
}

func (h *FandomHandler) PinThread(ctx context.Context, req *pb.PinThreadRequest) (*pb.PinThreadResponse, error) {
	t, err := h.threadUC.SetPinned(ctx, req.Id, req.Pinned)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "%v", err)
	}
	return &pb.PinThreadResponse{Thread: toProtoThread(t)}, nil
}

func (h *FandomHandler) DeleteThread(ctx context.Context, req *pb.DeleteThreadRequest) (*pb.DeleteThreadResponse, error) {
	if err := h.threadUC.Delete(ctx, req.Id); err != nil {
		return nil, status.Errorf(codes.Internal, "%v", err)
	}
	return &pb.DeleteThreadResponse{Success: true}, nil
}

// ── Message ───────────────────────────────────────────────────────────────────

func (h *FandomHandler) CreateMessage(ctx context.Context, req *pb.CreateMessageRequest) (*pb.CreateMessageResponse, error) {
	m, err := h.msgUC.Create(ctx, req.ThreadId, req.AuthorId, req.Content)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "%v", err)
	}
	return &pb.CreateMessageResponse{Message: toProtoMessage(m)}, nil
}

func (h *FandomHandler) GetMessage(ctx context.Context, req *pb.GetMessageRequest) (*pb.GetMessageResponse, error) {
	m, err := h.msgUC.GetByID(ctx, req.Id)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "%v", err)
	}
	return &pb.GetMessageResponse{Message: toProtoMessage(m)}, nil
}

func (h *FandomHandler) ListMessages(ctx context.Context, req *pb.ListMessagesRequest) (*pb.ListMessagesResponse, error) {
	msgs, total, err := h.msgUC.ListByThread(ctx, req.ThreadId, int(req.Page), int(req.Limit))
	if err != nil {
		return nil, status.Errorf(codes.Internal, "%v", err)
	}
	pbMsgs := make([]*pb.Message, len(msgs))
	for i, m := range msgs {
		pbMsgs[i] = toProtoMessage(m)
	}
	return &pb.ListMessagesResponse{Messages: pbMsgs, Total: int32(total)}, nil
}

func (h *FandomHandler) DeleteMessage(ctx context.Context, req *pb.DeleteMessageRequest) (*pb.DeleteMessageResponse, error) {
	if err := h.msgUC.Delete(ctx, req.Id); err != nil {
		return nil, status.Errorf(codes.Internal, "%v", err)
	}
	return &pb.DeleteMessageResponse{Success: true}, nil
}

// ── Group ─────────────────────────────────────────────────────────────────────

func (h *FandomHandler) CreateGroup(ctx context.Context, req *pb.CreateGroupRequest) (*pb.CreateGroupResponse, error) {
	g, err := h.groupUC.Create(ctx, req.FandomId, req.Name, req.Description, req.OwnerId)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "%v", err)
	}
	return &pb.CreateGroupResponse{Group: toProtoGroup(g)}, nil
}

func (h *FandomHandler) GetGroup(ctx context.Context, req *pb.GetGroupRequest) (*pb.GetGroupResponse, error) {
	g, err := h.groupUC.GetByID(ctx, req.Id)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "%v", err)
	}
	return &pb.GetGroupResponse{Group: toProtoGroup(g)}, nil
}

func (h *FandomHandler) ListGroups(ctx context.Context, req *pb.ListGroupsRequest) (*pb.ListGroupsResponse, error) {
	groups, total, err := h.groupUC.ListByFandom(ctx, req.FandomId, int(req.Page), int(req.Limit))
	if err != nil {
		return nil, status.Errorf(codes.Internal, "%v", err)
	}
	pbGroups := make([]*pb.Group, len(groups))
	for i, g := range groups {
		pbGroups[i] = toProtoGroup(g)
	}
	return &pb.ListGroupsResponse{Groups: pbGroups, Total: int32(total)}, nil
}

func (h *FandomHandler) InviteToGroup(ctx context.Context, req *pb.InviteToGroupRequest) (*pb.InviteToGroupResponse, error) {
	// toEmail would come from user-service lookup in real impl
	if err := h.groupUC.InviteUser(ctx, req.GroupId, req.UserId, "user@example.com"); err != nil {
		return nil, status.Errorf(codes.Internal, "%v", err)
	}
	return &pb.InviteToGroupResponse{Success: true}, nil
}

func (h *FandomHandler) JoinGroup(ctx context.Context, req *pb.JoinGroupRequest) (*pb.JoinGroupResponse, error) {
	m, err := h.groupUC.JoinByToken(ctx, req.GroupId, req.UserId, req.InviteToken)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "%v", err)
	}
	return &pb.JoinGroupResponse{Member: toProtoMember(m)}, nil
}

func (h *FandomHandler) ListGroupMembers(ctx context.Context, req *pb.ListGroupMembersRequest) (*pb.ListGroupMembersResponse, error) {
	members, err := h.groupUC.ListMembers(ctx, req.GroupId)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "%v", err)
	}
	pbMembers := make([]*pb.GroupMember, len(members))
	for i, m := range members {
		pbMembers[i] = toProtoMember(m)
	}
	return &pb.ListGroupMembersResponse{Members: pbMembers}, nil
}

func (h *FandomHandler) RemoveGroupMember(ctx context.Context, req *pb.RemoveGroupMemberRequest) (*pb.RemoveGroupMemberResponse, error) {
	if err := h.groupUC.RemoveMember(ctx, req.GroupId, req.UserId); err != nil {
		return nil, status.Errorf(codes.Internal, "%v", err)
	}
	return &pb.RemoveGroupMemberResponse{Success: true}, nil
}

// ── Mappers ───────────────────────────────────────────────────────────────────

func toProtoFandom(f *domain.Fandom) *pb.Fandom {
	return &pb.Fandom{
		Id: f.ID, Name: f.Name, Description: f.Description,
		ImageUrl: f.ImageURL, Approved: f.Approved, OwnerId: f.OwnerID,
		CreatedAt: timestamppb.New(f.CreatedAt),
	}
}

func toProtoThread(t *domain.Thread) *pb.Thread {
	return &pb.Thread{
		Id: t.ID, FandomId: t.FandomID, Title: t.Title,
		AuthorId: t.AuthorID, Pinned: t.Pinned,
		CreatedAt: timestamppb.New(t.CreatedAt),
	}
}

func toProtoMessage(m *domain.Message) *pb.Message {
	return &pb.Message{
		Id: m.ID, ThreadId: m.ThreadID, AuthorId: m.AuthorID,
		Content: m.Content, CreatedAt: timestamppb.New(m.CreatedAt),
	}
}

func toProtoGroup(g *domain.Group) *pb.Group {
	return &pb.Group{
		Id: g.ID, FandomId: g.FandomID, Name: g.Name,
		Description: g.Description, OwnerId: g.OwnerID,
		CreatedAt: timestamppb.New(g.CreatedAt),
	}
}

func toProtoMember(m *domain.GroupMember) *pb.GroupMember {
	return &pb.GroupMember{
		GroupId: m.GroupID, UserId: m.UserID, Role: m.Role,
		JoinedAt: timestamppb.New(m.JoinedAt),
	}
}
