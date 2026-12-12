package service

import (
	"context"

	bffbbsv1 "common/proto/gen/bff_bbs/im/v1"
	commonenums "common/proto/gen/common/enums/v1"
	imv1 "common/proto/gen/im/v1"

	"bff_bbs/internal/biz/model"
	"bff_bbs/internal/biz/usecase"

	"github.com/go-kratos/kratos/v3/transport/grpc"
	"github.com/go-kratos/kratos/v3/transport/http"
)

type PrivateChatService struct {
	bffbbsv1.UnimplementedPrivateChatServiceServer
	imServiceSupport
}

func NewPrivateChatService(im *usecase.IMUsecase) *PrivateChatService {
	return &PrivateChatService{im: im}
}

func (*PrivateChatService) RegisterGrpc(*grpc.Server) {}

func (s *PrivateChatService) RegisterHTTP(server *http.Server) {
	bffbbsv1.RegisterPrivateChatServiceHTTPServer(server, s)
}

func (s *PrivateChatService) ListPrivateChatSessions(ctx context.Context, req *bffbbsv1.ListPrivateChatSessions_Req) (*bffbbsv1.ListPrivateChatSessions_Resp, error) {
	user, err := s.currentUser(ctx)
	if err != nil {
		return nil, err
	}
	resp, err := s.im.ListPrivateChatSessions(ctx, &imv1.ListPrivateChatSessions_Req{UserId: user.ID, Page: req.GetPage()})
	if err != nil {
		return nil, err
	}
	rows := make([]*bffbbsv1.PrivateChatSession, 0, len(resp.GetRows()))
	userIDs := make([]int64, 0, len(resp.GetRows()))
	for _, row := range resp.GetRows() {
		if row.GetPeerUserId() > 0 {
			userIDs = append(userIDs, row.GetPeerUserId())
		}
	}
	profiles, err := s.im.MapChatProfiles(ctx, userIDs)
	if err != nil {
		return nil, err
	}
	onlineStatuses, err := s.im.QueryChatOnline(ctx, userIDs)
	if err != nil {
		onlineStatuses = map[int64]bool{}
	}
	for _, row := range resp.GetRows() {
		rows = append(rows, s.privateChatSession(row, profiles[row.GetPeerUserId()], onlineStatuses[row.GetPeerUserId()]))
	}
	return &bffbbsv1.ListPrivateChatSessions_Resp{Page: resp.GetPage(), Rows: rows}, nil
}

func (s *PrivateChatService) ListPrivateChatMessages(ctx context.Context, req *bffbbsv1.ListPrivateChatMessages_Req) (*bffbbsv1.ListPrivateChatMessages_Resp, error) {
	user, err := s.currentUser(ctx)
	if err != nil {
		return nil, err
	}
	resp, err := s.im.ListPrivateChatMessages(ctx, &imv1.ListPrivateChatMessages_Req{UserId: user.ID, PeerUserId: req.GetPeerUserId(), BeforeId: req.GetBeforeId(), Page: req.GetPage()})
	if err != nil {
		return nil, err
	}
	rows := make([]*bffbbsv1.PrivateChatMessage, 0, len(resp.GetRows()))
	for _, row := range resp.GetRows() {
		rows = append(rows, s.privateChatMessage(row))
	}
	return &bffbbsv1.ListPrivateChatMessages_Resp{Page: resp.GetPage(), Rows: rows}, nil
}

func (s *PrivateChatService) CountPrivateChatUnread(ctx context.Context, _ *bffbbsv1.CountPrivateChatUnread_Req) (*bffbbsv1.CountPrivateChatUnread_Resp, error) {
	user, err := s.currentUser(ctx)
	if err != nil {
		return nil, err
	}
	count, err := s.im.CountPrivateChatUnread(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	return &bffbbsv1.CountPrivateChatUnread_Resp{Count: count}, nil
}

func (s *PrivateChatService) SendPrivateChatMessage(ctx context.Context, req *bffbbsv1.SendPrivateChatMessage_Req) (*bffbbsv1.SendPrivateChatMessage_Resp, error) {
	user, err := s.currentUser(ctx)
	if err != nil {
		return nil, err
	}
	resp, err := s.im.SendPrivateChatMessage(ctx, &imv1.SendPrivateChatMessage_Req{SenderId: user.ID, ReceiverId: req.GetReceiverId(), ClientMessageId: req.GetClientMessageId(), Content: req.GetContent()})
	if err != nil {
		return nil, err
	}
	return &bffbbsv1.SendPrivateChatMessage_Resp{Message: s.privateChatMessage(resp.GetMessage())}, nil
}

func (s *PrivateChatService) RevokePrivateChatMessage(ctx context.Context, req *bffbbsv1.RevokePrivateChatMessage_Req) (*bffbbsv1.RevokePrivateChatMessage_Resp, error) {
	user, err := s.currentUser(ctx)
	if err != nil {
		return nil, err
	}
	resp, err := s.im.RevokePrivateChatMessage(ctx, &imv1.RevokePrivateChatMessage_Req{UserId: user.ID, MessageId: req.GetMessageId()})
	if err != nil {
		return nil, err
	}
	return &bffbbsv1.RevokePrivateChatMessage_Resp{Message: s.privateChatMessage(resp.GetMessage())}, nil
}

func (s *PrivateChatService) MarkPrivateChatSessionRead(ctx context.Context, req *bffbbsv1.MarkPrivateChatSessionRead_Req) (*bffbbsv1.MarkPrivateChatSessionRead_Resp, error) {
	user, err := s.currentUser(ctx)
	if err != nil {
		return nil, err
	}
	err = s.im.MarkPrivateChatSessionRead(ctx, &imv1.MarkPrivateChatSessionRead_Req{UserId: user.ID, PeerUserId: req.GetPeerUserId(), MessageId: req.GetMessageId()})
	return &bffbbsv1.MarkPrivateChatSessionRead_Resp{}, err
}

func (s *PrivateChatService) SetPrivateChatSessionMuted(ctx context.Context, req *bffbbsv1.SetPrivateChatSessionMuted_Req) (*bffbbsv1.SetPrivateChatSessionMuted_Resp, error) {
	user, err := s.currentUser(ctx)
	if err != nil {
		return nil, err
	}
	err = s.im.SetPrivateChatSessionMuted(ctx, &imv1.SetPrivateChatSessionMuted_Req{UserId: user.ID, PeerUserId: req.GetPeerUserId(), Muted: req.GetMuted()})
	return &bffbbsv1.SetPrivateChatSessionMuted_Resp{}, err
}

func (s *PrivateChatService) SetPrivateChatSessionPinned(ctx context.Context, req *bffbbsv1.SetPrivateChatSessionPinned_Req) (*bffbbsv1.SetPrivateChatSessionPinned_Resp, error) {
	user, err := s.currentUser(ctx)
	if err != nil {
		return nil, err
	}
	err = s.im.SetPrivateChatSessionPinned(ctx, &imv1.SetPrivateChatSessionPinned_Req{UserId: user.ID, PeerUserId: req.GetPeerUserId(), Pinned: req.GetPinned()})
	return &bffbbsv1.SetPrivateChatSessionPinned_Resp{}, err
}

func (*PrivateChatService) privateChatMessage(row *imv1.PrivateChatMessage) *bffbbsv1.PrivateChatMessage {
	if row == nil {
		return nil
	}
	return &bffbbsv1.PrivateChatMessage{Id: row.GetId(), SenderId: row.GetSenderId(), ReceiverId: row.GetReceiverId(), Content: row.GetContent(), MessageType: commonenums.IMMessageType(row.GetMessageType()), Revoked: row.GetRevoked(), CreatedAt: row.GetCreatedAt(), RevokedAt: row.GetRevokedAt()}
}

func (s *PrivateChatService) privateChatSession(row *imv1.PrivateChatSession, profile *model.AccountProfile, online bool) *bffbbsv1.PrivateChatSession {
	if row == nil {
		return nil
	}
	session := &bffbbsv1.PrivateChatSession{PeerUserId: row.GetPeerUserId(), LastReadMessageId: row.GetLastReadMessageId(), UnreadCount: row.GetUnreadCount(), Muted: row.GetMuted(), Pinned: row.GetPinned(), LastMessage: s.privateChatMessage(row.GetLastMessage()), LastMessageAt: row.GetLastMessageAt()}
	if profile != nil {
		session.Peer = &bffbbsv1.PrivateChatMember{UserId: profile.ID, Name: profile.Name, Nickname: profile.Nickname, AvatarUrl: profile.AvatarURL, Online: online}
	}
	return session
}
