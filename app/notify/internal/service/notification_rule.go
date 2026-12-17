package service

import (
	"context"

	commonmodel "common/pkg/model"
	commonv1 "common/proto/gen/common/v1"
	v1 "common/proto/gen/notify/v1"

	"notify/internal/biz/model"
	"notify/internal/biz/usecase"
	notifyenum "notify/internal/enum"

	"github.com/go-kratos/kratos/v3/transport/grpc"
	"github.com/go-kratos/kratos/v3/transport/http"
	"github.com/samber/lo"
)

type NotificationRuleService struct {
	v1.UnimplementedNotifyNotificationRuleServiceServer
	timestampSupport
	templateUsecase *usecase.TemplateUsecase
}

func NewNotificationRuleService(templateUsecase *usecase.TemplateUsecase) *NotificationRuleService {
	return &NotificationRuleService{templateUsecase: templateUsecase}
}

func (s *NotificationRuleService) RegisterGrpc(gs *grpc.Server) {
	v1.RegisterNotifyNotificationRuleServiceServer(gs, s)
}

func (*NotificationRuleService) RegisterHTTP(*http.Server) {}

func (s *NotificationRuleService) PageStationNotificationRules(ctx context.Context, req *v1.PageStationNotificationRules_Req) (*v1.PageStationNotificationRules_Resp, error) {
	rows, page, err := s.pageNotificationRules(ctx, req.GetPage(), req.NotificationType, req.Language, req.Enabled, notifyenum.NotificationChannelStation)
	if err != nil {
		return nil, err
	}
	return &v1.PageStationNotificationRules_Resp{Rows: rows, Page: page.ToProto()}, nil
}

func (s *NotificationRuleService) PageEmailNotificationRules(ctx context.Context, req *v1.PageEmailNotificationRules_Req) (*v1.PageEmailNotificationRules_Resp, error) {
	rows, page, err := s.pageNotificationRules(ctx, req.GetPage(), req.NotificationType, req.Language, req.Enabled, notifyenum.NotificationChannelEmail)
	if err != nil {
		return nil, err
	}
	return &v1.PageEmailNotificationRules_Resp{Rows: rows, Page: page.ToProto()}, nil
}

func (s *NotificationRuleService) PageTencentSMSNotificationRules(ctx context.Context, req *v1.PageTencentSMSNotificationRules_Req) (*v1.PageTencentSMSNotificationRules_Resp, error) {
	rows, page, err := s.pageNotificationRules(ctx, req.GetPage(), req.NotificationType, req.Language, req.Enabled, notifyenum.NotificationChannelTencentSMS)
	if err != nil {
		return nil, err
	}
	return &v1.PageTencentSMSNotificationRules_Resp{Rows: rows, Page: page.ToProto()}, nil
}

func (s *NotificationRuleService) PageLarkWebhookNotificationRules(ctx context.Context, req *v1.PageLarkWebhookNotificationRules_Req) (*v1.PageLarkWebhookNotificationRules_Resp, error) {
	rows, page, err := s.pageNotificationRules(ctx, req.GetPage(), req.NotificationType, req.Language, req.Enabled, notifyenum.NotificationChannelLarkWebhook)
	if err != nil {
		return nil, err
	}
	return &v1.PageLarkWebhookNotificationRules_Resp{Rows: rows, Page: page.ToProto()}, nil
}

func (s *NotificationRuleService) pageNotificationRules(ctx context.Context, pageReq *commonv1.PageReq, notificationType, language *string, enabled *bool, channel notifyenum.NotificationChannel) ([]*v1.NotificationRuleRow, *commonmodel.PageResp, error) {
	query := &usecase.PageNotificationRulesReq{Page: commonmodel.PageReqFromProto(pageReq)}
	if notificationType != nil {
		value := notifyenum.NotificationType(*notificationType)
		query.NotificationType = &value
	}
	query.Channel = &channel
	if language != nil {
		value := notifyenum.Language(*language)
		query.Language = &value
	}
	query.Enabled = enabled
	page, err := s.templateUsecase.PageRules(ctx, query)
	if err != nil {
		return nil, nil, err
	}
	return lo.Map(page.Rows, func(row *model.NotificationRule, _ int) *v1.NotificationRuleRow {
		return &v1.NotificationRuleRow{
			Id: row.ID, NotificationType: row.NotificationType.String(), Channel: row.Channel.String(), Language: row.Language.String(),
			Enabled: row.Enabled, CreatedAt: s.timestamp(row.CreatedAt), UpdatedAt: s.timestamp(row.UpdatedAt),
			CreatedById: row.CreatedByID, UpdatedById: row.UpdatedByID,
		}
	}), page.Page, nil
}

func (s *NotificationRuleService) UpdateNotificationRule(ctx context.Context, req *v1.UpdateNotificationRule_Req) (*v1.UpdateNotificationRule_Resp, error) {
	if err := s.templateUsecase.UpdateRule(ctx, &usecase.UpdateNotificationRuleReq{ID: req.GetId(), Enabled: req.GetEnabled(), OperatorID: req.GetOperatorId()}); err != nil {
		return nil, err
	}
	return &v1.UpdateNotificationRule_Resp{}, nil
}
