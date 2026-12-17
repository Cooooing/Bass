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

type TencentSMSTemplateService struct {
	v1.UnimplementedNotifyTencentSMSTemplateServiceServer
	timestampSupport
	templateUsecase *usecase.TencentSMSTemplateUsecase
}

func NewTencentSMSTemplateService(templateUsecase *usecase.TencentSMSTemplateUsecase) *TencentSMSTemplateService {
	return &TencentSMSTemplateService{templateUsecase: templateUsecase}
}
func (s *TencentSMSTemplateService) RegisterGrpc(gs *grpc.Server) {
	v1.RegisterNotifyTencentSMSTemplateServiceServer(gs, s)
}
func (*TencentSMSTemplateService) RegisterHTTP(*http.Server) {}

func (s *TencentSMSTemplateService) PageTencentSMSTemplates(ctx context.Context, req *v1.PageTencentSMSTemplates_Req) (*v1.PageTencentSMSTemplates_Resp, error) {
	notificationType := notifyenum.NotificationType(req.GetNotificationType())
	if req.GetNotificationType() != "" && !lo.Contains(notifyenum.NotificationTypeMap.EnumValues(), notificationType.String()) {
		return nil, fmt.Errorf("unknown notification type %q", req.GetNotificationType())
	}
	language := notifyenum.Language(req.GetLanguage())
	if req.GetLanguage() != "" && !lo.Contains(notifyenum.LanguageMap.EnumValues(), language.String()) {
		return nil, fmt.Errorf("unknown template language %q", req.GetLanguage())
	}
	query := &usecase.PageTencentSMSTemplatesReq{Page: commonmodel.PageReqFromProto(req.GetPage())}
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
	rows := make([]*v1.PageTencentSMSTemplates_Resp_Row, 0, len(result.Rows))
	for _, row := range result.Rows {
		rows = append(rows, &v1.PageTencentSMSTemplates_Resp_Row{RuleId: row.Rule.ID, NotificationType: row.Rule.NotificationType.String(), Language: row.Rule.Language.String(), SmsSdkAppId: row.Template.SMSSDKAppID, SignName: row.Template.SignName, ProviderTemplateId: row.Template.ProviderTemplateID, ParamTemplates: row.Template.ParamTemplates, CreatedAt: s.timestamp(row.Rule.CreatedAt), UpdatedAt: s.timestamp(row.Rule.UpdatedAt), CreatedById: row.Rule.CreatedByID, UpdatedById: row.Rule.UpdatedByID})
	}
	return &v1.PageTencentSMSTemplates_Resp{Rows: rows, Page: result.Page.ToProto()}, nil
}

func (s *TencentSMSTemplateService) UpdateTencentSMSTemplate(ctx context.Context, req *v1.UpdateTencentSMSTemplate_Req) (*v1.UpdateTencentSMSTemplate_Resp, error) {
	version, err := s.templateUsecase.Update(ctx, &usecase.UpdateTencentSMSTemplateReq{RuleID: req.GetRuleId(), SMSSDKAppID: req.GetSmsSdkAppId(), SignName: req.GetSignName(), ProviderTemplateID: req.GetProviderTemplateId(), ParamTemplates: req.GetParamTemplates(), OperatorID: req.GetOperatorId()})
	if err != nil {
		return nil, err
	}
	return &v1.UpdateTencentSMSTemplate_Resp{Version: version}, nil
}

func (s *TencentSMSTemplateService) PageTencentSMSTemplateVersions(ctx context.Context, req *v1.PageTencentSMSTemplateVersions_Req) (*v1.PageTencentSMSTemplateVersions_Resp, error) {
	result, err := s.templateUsecase.PageVersions(ctx, &usecase.PageTencentSMSTemplateVersionsReq{RuleID: req.GetRuleId(), Page: commonmodel.PageReqFromProto(req.GetPage())})
	if err != nil {
		return nil, err
	}
	return &v1.PageTencentSMSTemplateVersions_Resp{Rows: lo.Map(result.Rows, func(row *model.NotificationTencentSMSTemplateVersion, _ int) *v1.PageTencentSMSTemplateVersions_Resp_Row {
		return &v1.PageTencentSMSTemplateVersions_Resp_Row{Version: row.Version, SmsSdkAppId: row.SMSSDKAppID, SignName: row.SignName, ProviderTemplateId: row.ProviderTemplateID, ParamTemplates: row.ParamTemplates, CreatedById: row.CreatedByID, CreatedAt: s.timestamp(row.CreatedAt)}
	}), Page: result.Page.ToProto()}, nil
}
