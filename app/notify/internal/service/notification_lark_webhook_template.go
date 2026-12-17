package service

import (
	"context"
	"fmt"

	commonmodel "common/pkg/model"
	v1 "common/proto/gen/notify/v1"

	"notify/internal/biz/model"
	"notify/internal/biz/usecase"
	notifyenum "notify/internal/enum"

	"github.com/go-kratos/kratos/v3/transport/grpc"
	"github.com/go-kratos/kratos/v3/transport/http"
	"github.com/samber/lo"
)

type LarkWebhookTemplateService struct {
	v1.UnimplementedNotifyLarkWebhookTemplateServiceServer
	timestampSupport
	templateUsecase *usecase.LarkWebhookTemplateUsecase
}

func NewLarkWebhookTemplateService(templateUsecase *usecase.LarkWebhookTemplateUsecase) *LarkWebhookTemplateService {
	return &LarkWebhookTemplateService{templateUsecase: templateUsecase}
}
func (s *LarkWebhookTemplateService) RegisterGrpc(gs *grpc.Server) {
	v1.RegisterNotifyLarkWebhookTemplateServiceServer(gs, s)
}
func (*LarkWebhookTemplateService) RegisterHTTP(*http.Server) {}

func (s *LarkWebhookTemplateService) PageLarkWebhookTemplates(ctx context.Context, req *v1.PageLarkWebhookTemplates_Req) (*v1.PageLarkWebhookTemplates_Resp, error) {
	notificationType := notifyenum.NotificationType(req.GetNotificationType())
	if req.GetNotificationType() != "" && !lo.Contains(notifyenum.NotificationTypeMap.EnumValues(), notificationType.String()) {
		return nil, fmt.Errorf("unknown notification type %q", req.GetNotificationType())
	}
	language := notifyenum.Language(req.GetLanguage())
	if req.GetLanguage() != "" && !lo.Contains(notifyenum.LanguageMap.EnumValues(), language.String()) {
		return nil, fmt.Errorf("unknown template language %q", req.GetLanguage())
	}
	query := &usecase.PageLarkWebhookTemplatesReq{Page: commonmodel.PageReqFromProto(req.GetPage())}
	if req.GetNotificationType() != "" {
		query.NotificationType = &notificationType
	}
	if req.GetLanguage() != "" {
		query.Language = &language
	}
	result, err := s.templateUsecase.Page(ctx, query)
	if err != nil {
		return nil, err
	}
	rows := make([]*v1.PageLarkWebhookTemplates_Resp_Row, 0, len(result.Rows))
	for _, row := range result.Rows {
		rows = append(rows, &v1.PageLarkWebhookTemplates_Resp_Row{RuleId: row.Rule.ID, NotificationType: row.Rule.NotificationType.String(), Language: row.Rule.Language.String(), WebhookId: row.Template.WebhookID, Token: row.Template.Token, Secret: row.Template.Secret, MsgType: row.Template.MsgType, ContentTemplate: row.Template.ContentTemplate, CreatedAt: s.timestamp(row.Rule.CreatedAt), UpdatedAt: s.timestamp(row.Rule.UpdatedAt), CreatedById: row.Rule.CreatedByID, UpdatedById: row.Rule.UpdatedByID})
	}
	return &v1.PageLarkWebhookTemplates_Resp{Rows: rows, Page: result.Page.ToProto()}, nil
}

func (s *LarkWebhookTemplateService) UpdateLarkWebhookTemplate(ctx context.Context, req *v1.UpdateLarkWebhookTemplate_Req) (*v1.UpdateLarkWebhookTemplate_Resp, error) {
	// #nosec G117 -- Administrators configure the webhook secret as part of this template.
	version, err := s.templateUsecase.Update(ctx, &usecase.UpdateLarkWebhookTemplateReq{RuleID: req.GetRuleId(), WebhookID: req.GetWebhookId(), Token: req.GetToken(), Secret: req.GetSecret(), MsgType: req.GetMsgType(), ContentTemplate: req.GetContentTemplate(), OperatorID: req.GetOperatorId()})
	if err != nil {
		return nil, err
	}
	return &v1.UpdateLarkWebhookTemplate_Resp{Version: version}, nil
}

func (s *LarkWebhookTemplateService) PageLarkWebhookTemplateVersions(ctx context.Context, req *v1.PageLarkWebhookTemplateVersions_Req) (*v1.PageLarkWebhookTemplateVersions_Resp, error) {
	result, err := s.templateUsecase.PageVersions(ctx, &usecase.PageLarkWebhookTemplateVersionsReq{RuleID: req.GetRuleId(), Page: commonmodel.PageReqFromProto(req.GetPage())})
	if err != nil {
		return nil, err
	}
	return &v1.PageLarkWebhookTemplateVersions_Resp{Rows: lo.Map(result.Rows, func(row *model.NotificationLarkWebhookTemplateVersion, _ int) *v1.PageLarkWebhookTemplateVersions_Resp_Row {
		return &v1.PageLarkWebhookTemplateVersions_Resp_Row{Version: row.Version, WebhookId: row.WebhookID, Token: row.Token, Secret: row.Secret, MsgType: row.MsgType, ContentTemplate: row.ContentTemplate, CreatedById: row.CreatedByID, CreatedAt: s.timestamp(row.CreatedAt)}
	}), Page: result.Page.ToProto()}, nil
}
