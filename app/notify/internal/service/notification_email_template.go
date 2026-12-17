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

type EmailTemplateService struct {
	v1.UnimplementedNotifyEmailTemplateServiceServer
	timestampSupport
	templateUsecase *usecase.EmailTemplateUsecase
}

func NewEmailTemplateService(templateUsecase *usecase.EmailTemplateUsecase) *EmailTemplateService {
	return &EmailTemplateService{templateUsecase: templateUsecase}
}
func (s *EmailTemplateService) RegisterGrpc(gs *grpc.Server) {
	v1.RegisterNotifyEmailTemplateServiceServer(gs, s)
}
func (*EmailTemplateService) RegisterHTTP(*http.Server) {}

func (s *EmailTemplateService) PageEmailTemplates(ctx context.Context, req *v1.PageEmailTemplates_Req) (*v1.PageEmailTemplates_Resp, error) {
	notificationType := notifyenum.NotificationType(req.GetNotificationType())
	if req.GetNotificationType() != "" && !lo.Contains(notifyenum.NotificationTypeMap.EnumValues(), notificationType.String()) {
		return nil, fmt.Errorf("unknown notification type %q", req.GetNotificationType())
	}
	language := notifyenum.Language(req.GetLanguage())
	if req.GetLanguage() != "" && !lo.Contains(notifyenum.LanguageMap.EnumValues(), language.String()) {
		return nil, fmt.Errorf("unknown template language %q", req.GetLanguage())
	}
	query := &usecase.PageEmailTemplatesReq{Page: commonmodel.PageReqFromProto(req.GetPage())}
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
	return &v1.PageEmailTemplates_Resp{Rows: lo.Map(result.Rows, func(row *model.NotificationEmailTemplateRow, _ int) *v1.PageEmailTemplates_Resp_Row {
		return &v1.PageEmailTemplates_Resp_Row{RuleId: row.Rule.ID, NotificationType: row.Rule.NotificationType.String(), Language: row.Rule.Language.String(), SubjectTemplate: row.Template.SubjectTemplate, BodyTemplate: row.Template.BodyTemplate, ContentType: row.Template.ContentType, CreatedAt: s.timestamp(row.Rule.CreatedAt), UpdatedAt: s.timestamp(row.Rule.UpdatedAt), CreatedById: row.Rule.CreatedByID, UpdatedById: row.Rule.UpdatedByID}
	}), Page: result.Page.ToProto()}, nil
}

func (s *EmailTemplateService) UpdateEmailTemplate(ctx context.Context, req *v1.UpdateEmailTemplate_Req) (*v1.UpdateEmailTemplate_Resp, error) {
	version, err := s.templateUsecase.Update(ctx, &usecase.UpdateEmailTemplateReq{RuleID: req.GetRuleId(), SubjectTemplate: req.GetSubjectTemplate(), BodyTemplate: req.GetBodyTemplate(), ContentType: req.GetContentType(), OperatorID: req.GetOperatorId()})
	if err != nil {
		return nil, err
	}
	return &v1.UpdateEmailTemplate_Resp{Version: version}, nil
}

func (s *EmailTemplateService) PageEmailTemplateVersions(ctx context.Context, req *v1.PageEmailTemplateVersions_Req) (*v1.PageEmailTemplateVersions_Resp, error) {
	result, err := s.templateUsecase.PageVersions(ctx, &usecase.PageEmailTemplateVersionsReq{RuleID: req.GetRuleId(), Page: commonmodel.PageReqFromProto(req.GetPage())})
	if err != nil {
		return nil, err
	}
	return &v1.PageEmailTemplateVersions_Resp{Rows: lo.Map(result.Rows, func(row *model.NotificationEmailTemplateVersion, _ int) *v1.PageEmailTemplateVersions_Resp_Row {
		return &v1.PageEmailTemplateVersions_Resp_Row{Version: row.Version, SubjectTemplate: row.SubjectTemplate, BodyTemplate: row.BodyTemplate, ContentType: row.ContentType, CreatedById: row.CreatedByID, CreatedAt: s.timestamp(row.CreatedAt)}
	}), Page: result.Page.ToProto()}, nil
}
