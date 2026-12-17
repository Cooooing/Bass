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

type NotificationTencentSMSTemplateAdminService struct {
	v1.UnimplementedNotificationTencentSMSTemplateAdminServiceServer
	*NotificationTemplateSupport
}

func NewNotificationTencentSMSTemplateAdminService(client *rpc.NotifyClient, accounts *usecase.RbacAccountUsecase) *NotificationTencentSMSTemplateAdminService {
	return &NotificationTencentSMSTemplateAdminService{NotificationTemplateSupport: NewNotificationTemplateSupport(client, accounts)}
}
func (s *NotificationTencentSMSTemplateAdminService) RegisterGrpc(gs *grpc.Server) {
	v1.RegisterNotificationTencentSMSTemplateAdminServiceServer(gs, s)
}
func (s *NotificationTencentSMSTemplateAdminService) RegisterHTTP(hs *http.Server) {
	v1.RegisterNotificationTencentSMSTemplateAdminServiceHTTPServer(hs, s)
}

func (s *NotificationTencentSMSTemplateAdminService) PageTencentSMSTemplates(ctx context.Context, req *v1.PageTencentSMSTemplates_Req) (*v1.PageTencentSMSTemplates_Resp, error) {
	in := &notifyv1.PageTencentSMSTemplates_Req{}
	if err := s.bridge(req, in); err != nil {
		return nil, err
	}
	out, err := s.notifyClient.TencentSMSTemplate.PageTencentSMSTemplates(ctx, in)
	if err != nil {
		return nil, err
	}
	resp := &v1.PageTencentSMSTemplates_Resp{}
	if err := s.bridge(out, resp); err != nil {
		return nil, err
	}
	names, err := s.templateAccountNames(ctx, lo.FlatMap(resp.GetRows(), func(row *v1.PageTencentSMSTemplates_Resp_TencentSMSTemplateRow, _ int) []int64 {
		return []int64{row.GetCreatedById(), row.GetUpdatedById()}
	}))
	if err != nil {
		return nil, err
	}
	lo.ForEach(resp.GetRows(), func(row *v1.PageTencentSMSTemplates_Resp_TencentSMSTemplateRow, _ int) {
		row.CreatedByName = names[row.GetCreatedById()]
		row.UpdatedByName = names[row.GetUpdatedById()]
	})
	return resp, nil
}
func (s *NotificationTencentSMSTemplateAdminService) UpdateTencentSMSTemplate(ctx context.Context, req *v1.UpdateTencentSMSTemplate_Req) (*v1.UpdateTencentSMSTemplate_Resp, error) {
	id, err := s.operatorID(ctx)
	if err != nil {
		return nil, err
	}
	in := &notifyv1.UpdateTencentSMSTemplate_Req{}
	if err := s.bridge(req, in); err != nil {
		return nil, err
	}
	in.OperatorId = id
	out, err := s.notifyClient.TencentSMSTemplate.UpdateTencentSMSTemplate(ctx, in)
	if err != nil {
		return nil, err
	}
	resp := &v1.UpdateTencentSMSTemplate_Resp{}
	return resp, s.bridge(out, resp)
}
func (s *NotificationTencentSMSTemplateAdminService) PageTencentSMSTemplateVersions(ctx context.Context, req *v1.PageTencentSMSTemplateVersions_Req) (*v1.PageTencentSMSTemplateVersions_Resp, error) {
	in := &notifyv1.PageTencentSMSTemplateVersions_Req{}
	if err := s.bridge(req, in); err != nil {
		return nil, err
	}
	out, err := s.notifyClient.TencentSMSTemplate.PageTencentSMSTemplateVersions(ctx, in)
	if err != nil {
		return nil, err
	}
	resp := &v1.PageTencentSMSTemplateVersions_Resp{}
	if err := s.bridge(out, resp); err != nil {
		return nil, err
	}
	names, err := s.templateAccountNames(ctx, lo.Map(resp.GetRows(), func(row *v1.PageTencentSMSTemplateVersions_Resp_TencentSMSTemplateVersionRow, _ int) int64 {
		return row.GetCreatedById()
	}))
	if err != nil {
		return nil, err
	}
	lo.ForEach(resp.GetRows(), func(row *v1.PageTencentSMSTemplateVersions_Resp_TencentSMSTemplateVersionRow, _ int) {
		row.CreatedByName = names[row.GetCreatedById()]
	})
	return resp, nil
}
