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

type StationTemplateService struct {
	v1.UnimplementedNotifyStationTemplateServiceServer
	timestampSupport
	templateUsecase *usecase.StationTemplateUsecase
}

func NewStationTemplateService(templateUsecase *usecase.StationTemplateUsecase) *StationTemplateService {
	return &StationTemplateService{templateUsecase: templateUsecase}
}

func (s *StationTemplateService) RegisterGrpc(gs *grpc.Server) {
	v1.RegisterNotifyStationTemplateServiceServer(gs, s)
}

func (*StationTemplateService) RegisterHTTP(*http.Server) {}

func (s *StationTemplateService) PageStationTemplates(ctx context.Context, req *v1.PageStationTemplates_Req) (*v1.PageStationTemplates_Resp, error) {
	notificationType := notifyenum.NotificationType(req.GetNotificationType())
	if req.GetNotificationType() != "" && !lo.Contains(notifyenum.NotificationTypeMap.EnumValues(), notificationType.String()) {
		return nil, fmt.Errorf("unknown notification type %q", req.GetNotificationType())
	}
	language := notifyenum.Language(req.GetLanguage())
	if req.GetLanguage() != "" && !lo.Contains(notifyenum.LanguageMap.EnumValues(), language.String()) {
		return nil, fmt.Errorf("unknown template language %q", req.GetLanguage())
	}
	query := &usecase.PageStationTemplatesReq{Page: commonmodel.PageReqFromProto(req.GetPage())}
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
	return &v1.PageStationTemplates_Resp{
		Rows: lo.Map(result.Rows, func(row *model.NotificationStationTemplateRow, _ int) *v1.PageStationTemplates_Resp_Row {
			return &v1.PageStationTemplates_Resp_Row{RuleId: row.Rule.ID, NotificationType: row.Rule.NotificationType.String(), Language: row.Rule.Language.String(), TitleTemplate: row.Template.TitleTemplate, ContentTemplate: row.Template.ContentTemplate, CreatedAt: s.timestamp(row.Rule.CreatedAt), UpdatedAt: s.timestamp(row.Rule.UpdatedAt), CreatedById: row.Rule.CreatedByID, UpdatedById: row.Rule.UpdatedByID}
		}), Page: result.Page.ToProto(),
	}, nil
}

func (s *StationTemplateService) UpdateStationTemplate(ctx context.Context, req *v1.UpdateStationTemplate_Req) (*v1.UpdateStationTemplate_Resp, error) {
	version, err := s.templateUsecase.Update(ctx, &usecase.UpdateStationTemplateReq{RuleID: req.GetRuleId(), TitleTemplate: req.GetTitleTemplate(), ContentTemplate: req.GetContentTemplate(), OperatorID: req.GetOperatorId()})
	if err != nil {
		return nil, err
	}
	return &v1.UpdateStationTemplate_Resp{Version: version}, nil
}

func (s *StationTemplateService) PageStationTemplateVersions(ctx context.Context, req *v1.PageStationTemplateVersions_Req) (*v1.PageStationTemplateVersions_Resp, error) {
	result, err := s.templateUsecase.PageVersions(ctx, &usecase.PageStationTemplateVersionsReq{RuleID: req.GetRuleId(), Page: commonmodel.PageReqFromProto(req.GetPage())})
	if err != nil {
		return nil, err
	}
	return &v1.PageStationTemplateVersions_Resp{
		Rows: lo.Map(result.Rows, func(row *model.NotificationStationTemplateVersion, _ int) *v1.PageStationTemplateVersions_Resp_Row {
			return &v1.PageStationTemplateVersions_Resp_Row{Version: row.Version, TitleTemplate: row.TitleTemplate, ContentTemplate: row.ContentTemplate, CreatedById: row.CreatedByID, CreatedAt: s.timestamp(row.CreatedAt)}
		}), Page: result.Page.ToProto(),
	}, nil
}
