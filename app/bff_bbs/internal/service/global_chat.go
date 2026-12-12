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

type GlobalChatService struct {
	bffbbsv1.UnimplementedGlobalChatServiceServer
	imServiceSupport
}

func NewGlobalChatService(im *usecase.IMUsecase) *GlobalChatService {
	return &GlobalChatService{im: im}
}

func (*GlobalChatService) RegisterGrpc(*grpc.Server) {}

func (s *GlobalChatService) RegisterHTTP(server *http.Server) {
	bffbbsv1.RegisterGlobalChatServiceHTTPServer(server, s)
}

func (s *GlobalChatService) ListGlobalChatMessages(ctx context.Context, req *bffbbsv1.ListGlobalChatMessages_Req) (*bffbbsv1.ListGlobalChatMessages_Resp, error) {
	resp, err := s.im.ListGlobalChatMessages(ctx, &imv1.ListGlobalChatMessages_Req{BeforeId: req.GetBeforeId(), Page: req.GetPage()})
	if err != nil {
		return nil, err
	}
	userIDs := make([]int64, 0, len(resp.GetRows()))
	for _, row := range resp.GetRows() {
		if row.GetSenderId() > 0 {
			userIDs = append(userIDs, row.GetSenderId())
		}
	}
	profiles, err := s.im.MapChatProfiles(ctx, userIDs)
	if err != nil {
		return nil, err
	}
	rows := make([]*bffbbsv1.GlobalChatMessage, 0, len(resp.GetRows()))
	for _, row := range resp.GetRows() {
		rows = append(rows, s.globalChatMessage(row, profiles[row.GetSenderId()]))
	}
	return &bffbbsv1.ListGlobalChatMessages_Resp{Page: resp.GetPage(), Rows: rows}, nil
}

func (s *GlobalChatService) GetGlobalChatTopic(ctx context.Context, _ *bffbbsv1.GetGlobalChatTopic_Req) (*bffbbsv1.GetGlobalChatTopic_Resp, error) {
	resp, err := s.im.GetGlobalChatTopic(ctx)
	if err != nil {
		return nil, err
	}
	if resp.GetTopic() == nil {
		return &bffbbsv1.GetGlobalChatTopic_Resp{}, nil
	}
	topic := resp.GetTopic()
	return &bffbbsv1.GetGlobalChatTopic_Resp{Topic: &bffbbsv1.GlobalChatTopic{Id: topic.GetId(), UserId: topic.GetUserId(), Content: topic.GetContent(), PointsCost: topic.GetPointsCost(), CreatedAt: topic.GetCreatedAt()}}, nil
}

func (s *GlobalChatService) SetGlobalChatTopic(ctx context.Context, req *bffbbsv1.SetGlobalChatTopic_Req) (*bffbbsv1.SetGlobalChatTopic_Resp, error) {
	user, err := s.currentUser(ctx)
	if err != nil {
		return nil, err
	}
	resp, err := s.im.SetGlobalChatTopic(ctx, &imv1.SetGlobalChatTopic_Req{UserId: user.ID, Content: req.GetContent()})
	if err != nil {
		return nil, err
	}
	if resp.GetTopic() == nil {
		return &bffbbsv1.SetGlobalChatTopic_Resp{}, nil
	}
	topic := resp.GetTopic()
	return &bffbbsv1.SetGlobalChatTopic_Resp{Topic: &bffbbsv1.GlobalChatTopic{Id: topic.GetId(), UserId: topic.GetUserId(), Content: topic.GetContent(), PointsCost: topic.GetPointsCost(), CreatedAt: topic.GetCreatedAt()}}, nil
}

func (s *GlobalChatService) SendGlobalChatMessage(ctx context.Context, req *bffbbsv1.SendGlobalChatMessage_Req) (*bffbbsv1.SendGlobalChatMessage_Resp, error) {
	user, err := s.currentUser(ctx)
	if err != nil {
		return nil, err
	}
	resp, err := s.im.SendGlobalChatMessage(ctx, &imv1.SendGlobalChatMessage_Req{SenderId: user.ID, ClientMessageId: req.GetClientMessageId(), Content: req.GetContent()})
	if err != nil {
		return nil, err
	}
	profiles, err := s.im.MapChatProfiles(ctx, []int64{resp.GetMessage().GetSenderId()})
	if err != nil {
		return nil, err
	}
	return &bffbbsv1.SendGlobalChatMessage_Resp{Message: s.globalChatMessage(resp.GetMessage(), profiles[resp.GetMessage().GetSenderId()])}, nil
}

func (s *GlobalChatService) SendGlobalChatBarrage(ctx context.Context, req *bffbbsv1.SendGlobalChatBarrage_Req) (*bffbbsv1.SendGlobalChatBarrage_Resp, error) {
	user, err := s.currentUser(ctx)
	if err != nil {
		return nil, err
	}
	response, err := s.im.SendGlobalChatBarrage(ctx, &imv1.SendGlobalChatBarrage_Req{UserId: user.ID, Content: req.GetContent()})
	if err != nil {
		return nil, err
	}
	profiles, err := s.im.MapChatProfiles(ctx, []int64{response.GetBarrage().GetUserId()})
	if err != nil {
		return nil, err
	}
	return &bffbbsv1.SendGlobalChatBarrage_Resp{Barrage: s.globalChatBarrage(response.GetBarrage(), profiles[response.GetBarrage().GetUserId()])}, nil
}

func (s *GlobalChatService) ListGlobalChatBarrages(ctx context.Context, req *bffbbsv1.ListGlobalChatBarrages_Req) (*bffbbsv1.ListGlobalChatBarrages_Resp, error) {
	response, err := s.im.ListGlobalChatBarrages(ctx, &imv1.ListGlobalChatBarrages_Req{UserId: req.UserId, Page: req.GetPage()})
	if err != nil {
		return nil, err
	}
	userIDs := make([]int64, 0, len(response.GetRows()))
	for _, row := range response.GetRows() {
		if row.GetUserId() > 0 {
			userIDs = append(userIDs, row.GetUserId())
		}
	}
	profiles, err := s.im.MapChatProfiles(ctx, userIDs)
	if err != nil {
		return nil, err
	}
	rows := make([]*bffbbsv1.GlobalChatBarrage, 0, len(response.GetRows()))
	for _, row := range response.GetRows() {
		rows = append(rows, s.globalChatBarrage(row, profiles[row.GetUserId()]))
	}
	return &bffbbsv1.ListGlobalChatBarrages_Resp{Page: response.GetPage(), Rows: rows}, nil
}

func (s *GlobalChatService) RevokeGlobalChatMessage(ctx context.Context, req *bffbbsv1.RevokeGlobalChatMessage_Req) (*bffbbsv1.RevokeGlobalChatMessage_Resp, error) {
	user, err := s.currentUser(ctx)
	if err != nil {
		return nil, err
	}
	resp, err := s.im.RevokeGlobalChatMessage(ctx, &imv1.RevokeGlobalChatMessage_Req{UserId: user.ID, MessageId: req.GetMessageId()})
	if err != nil {
		return nil, err
	}
	profiles, err := s.im.MapChatProfiles(ctx, []int64{resp.GetMessage().GetSenderId()})
	if err != nil {
		return nil, err
	}
	return &bffbbsv1.RevokeGlobalChatMessage_Resp{Message: s.globalChatMessage(resp.GetMessage(), profiles[resp.GetMessage().GetSenderId()])}, nil
}

func (s *GlobalChatService) ListGlobalChatOnlineMembers(ctx context.Context, _ *bffbbsv1.ListGlobalChatOnlineMembers_Req) (*bffbbsv1.ListGlobalChatOnlineMembers_Resp, error) {
	profiles, err := s.im.ListGlobalChatOnlineMembers(ctx)
	if err != nil {
		return nil, err
	}
	rows := make([]*bffbbsv1.GlobalChatOnlineMember, 0, len(profiles))
	for _, profile := range profiles {
		if profile == nil {
			continue
		}
		rows = append(rows, &bffbbsv1.GlobalChatOnlineMember{UserId: profile.ID, Name: profile.Name, Nickname: profile.Nickname, AvatarUrl: profile.AvatarURL})
	}
	return &bffbbsv1.ListGlobalChatOnlineMembers_Resp{Rows: rows}, nil
}

func (*GlobalChatService) globalChatMessage(row *imv1.GlobalChatMessage, profile *model.AccountProfile) *bffbbsv1.GlobalChatMessage {
	if row == nil {
		return nil
	}
	message := &bffbbsv1.GlobalChatMessage{Id: row.GetId(), SenderId: row.GetSenderId(), Content: row.GetContent(), MessageType: commonenums.IMMessageType(row.GetMessageType()), Revoked: row.GetRevoked(), CreatedAt: row.GetCreatedAt(), RevokedAt: row.GetRevokedAt()}
	if profile != nil {
		message.Sender = &bffbbsv1.GlobalChatMember{UserId: profile.ID, Name: profile.Name, Nickname: profile.Nickname, AvatarUrl: profile.AvatarURL}
	}
	return message
}

func (*GlobalChatService) globalChatBarrage(row *imv1.GlobalChatBarrage, profile *model.AccountProfile) *bffbbsv1.GlobalChatBarrage {
	if row == nil {
		return nil
	}
	barrage := &bffbbsv1.GlobalChatBarrage{Id: row.GetId(), UserId: row.GetUserId(), Content: row.GetContent(), PointsCost: row.GetPointsCost(), CreatedAt: row.GetCreatedAt()}
	if profile != nil {
		barrage.Sender = &bffbbsv1.GlobalChatMember{UserId: profile.ID, Name: profile.Name, Nickname: profile.Nickname, AvatarUrl: profile.AvatarURL}
	}
	return barrage
}
