//nolint:dupl // Separate protobuf services intentionally mirror the same account-audit forwarding flow.
package service

import (
	"context"

	"common/pkg/client/rpc"
	v1 "common/proto/gen/bff_bbs_admin/notification/v1"
	notifyv1 "common/proto/gen/notify/v1"

	"bff_bbs_admin/internal/biz/usecase"

	"github.com/go-kratos/kratos/v3/transport/grpc"
	"github.com/go-kratos/kratos/v3/transport/http"
	"github.com/samber/lo"
)

type NotificationStationTemplateAdminService struct {
	v1.UnimplementedNotificationStationTemplateAdminServiceServer
	*NotificationTemplateSupport
}

func NewNotificationStationTemplateAdminService(client *rpc.NotifyClient, accounts *usecase.RbacAccountUsecase) *NotificationStationTemplateAdminService {
	return &NotificationStationTemplateAdminService{NotificationTemplateSupport: NewNotificationTemplateSupport(client, accounts)}
}
func (s *NotificationStationTemplateAdminService) RegisterGrpc(gs *grpc.Server) {
	v1.RegisterNotificationStationTemplateAdminServiceServer(gs, s)
}
func (s *NotificationStationTemplateAdminService) RegisterHTTP(hs *http.Server) {
	v1.RegisterNotificationStationTemplateAdminServiceHTTPServer(hs, s)
}

func (s *NotificationStationTemplateAdminService) PageStationTemplates(ctx context.Context, req *v1.PageStationTemplates_Req) (*v1.PageStationTemplates_Resp, error) {
	internal := &notifyv1.PageStationTemplates_Req{}
	if err := s.bridge(req, internal); err != nil {
		return nil, err
	}
	result, err := s.notifyClient.StationTemplate.PageStationTemplates(ctx, internal)
	if err != nil {
		return nil, err
	}
	resp := &v1.PageStationTemplates_Resp{}
	if err := s.bridge(result, resp); err != nil {
		return nil, err
	}
	names, err := s.templateAccountNames(ctx, lo.FlatMap(resp.GetRows(), func(row *v1.PageStationTemplates_Resp_StationTemplateRow, _ int) []int64 {
		return []int64{row.GetCreatedById(), row.GetUpdatedById()}
	}))
	if err != nil {
		return nil, err
	}
	lo.ForEach(resp.GetRows(), func(row *v1.PageStationTemplates_Resp_StationTemplateRow, _ int) {
		row.CreatedByName = names[row.GetCreatedById()]
		row.UpdatedByName = names[row.GetUpdatedById()]
	})
	return resp, nil
}

func (s *NotificationStationTemplateAdminService) UpdateStationTemplate(ctx context.Context, req *v1.UpdateStationTemplate_Req) (*v1.UpdateStationTemplate_Resp, error) {
	operatorID, err := s.operatorID(ctx)
	if err != nil {
		return nil, err
	}
	internal := &notifyv1.UpdateStationTemplate_Req{}
	if err := s.bridge(req, internal); err != nil {
		return nil, err
	}
	internal.OperatorId = operatorID
	result, err := s.notifyClient.StationTemplate.UpdateStationTemplate(ctx, internal)
	if err != nil {
		return nil, err
	}
	resp := &v1.UpdateStationTemplate_Resp{}
	return resp, s.bridge(result, resp)
}

func (s *NotificationStationTemplateAdminService) PageStationTemplateVersions(ctx context.Context, req *v1.PageStationTemplateVersions_Req) (*v1.PageStationTemplateVersions_Resp, error) {
	internal := &notifyv1.PageStationTemplateVersions_Req{}
	if err := s.bridge(req, internal); err != nil {
		return nil, err
	}
	result, err := s.notifyClient.StationTemplate.PageStationTemplateVersions(ctx, internal)
	if err != nil {
		return nil, err
	}
	resp := &v1.PageStationTemplateVersions_Resp{}
	if err := s.bridge(result, resp); err != nil {
		return nil, err
	}
	names, err := s.templateAccountNames(ctx, lo.Map(resp.GetRows(), func(row *v1.PageStationTemplateVersions_Resp_StationTemplateVersionRow, _ int) int64 {
		return row.GetCreatedById()
	}))
	if err != nil {
		return nil, err
	}
	lo.ForEach(resp.GetRows(), func(row *v1.PageStationTemplateVersions_Resp_StationTemplateVersionRow, _ int) {
		row.CreatedByName = names[row.GetCreatedById()]
	})
	return resp, nil
}
