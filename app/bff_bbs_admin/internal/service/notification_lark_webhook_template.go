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

type NotificationLarkWebhookTemplateAdminService struct {
	v1.UnimplementedNotificationLarkWebhookTemplateAdminServiceServer
	*NotificationTemplateSupport
}

func NewNotificationLarkWebhookTemplateAdminService(client *rpc.NotifyClient, accounts *usecase.RbacAccountUsecase) *NotificationLarkWebhookTemplateAdminService {
	return &NotificationLarkWebhookTemplateAdminService{NotificationTemplateSupport: NewNotificationTemplateSupport(client, accounts)}
}
func (s *NotificationLarkWebhookTemplateAdminService) RegisterGrpc(gs *grpc.Server) {
	v1.RegisterNotificationLarkWebhookTemplateAdminServiceServer(gs, s)
}
func (s *NotificationLarkWebhookTemplateAdminService) RegisterHTTP(hs *http.Server) {
	v1.RegisterNotificationLarkWebhookTemplateAdminServiceHTTPServer(hs, s)
}

func (s *NotificationLarkWebhookTemplateAdminService) PageLarkWebhookTemplates(ctx context.Context, req *v1.PageLarkWebhookTemplates_Req) (*v1.PageLarkWebhookTemplates_Resp, error) {
	in := &notifyv1.PageLarkWebhookTemplates_Req{}
	if err := s.bridge(req, in); err != nil {
		return nil, err
	}
	out, err := s.notifyClient.LarkWebhookTemplate.PageLarkWebhookTemplates(ctx, in)
	if err != nil {
		return nil, err
	}
	resp := &v1.PageLarkWebhookTemplates_Resp{}
	if err := s.bridge(out, resp); err != nil {
		return nil, err
	}
	names, err := s.templateAccountNames(ctx, lo.FlatMap(resp.GetRows(), func(row *v1.PageLarkWebhookTemplates_Resp_LarkWebhookTemplateRow, _ int) []int64 {
		return []int64{row.GetCreatedById(), row.GetUpdatedById()}
	}))
	if err != nil {
		return nil, err
	}
	lo.ForEach(resp.GetRows(), func(row *v1.PageLarkWebhookTemplates_Resp_LarkWebhookTemplateRow, _ int) {
		row.CreatedByName = names[row.GetCreatedById()]
		row.UpdatedByName = names[row.GetUpdatedById()]
	})
	return resp, nil
}
func (s *NotificationLarkWebhookTemplateAdminService) UpdateLarkWebhookTemplate(ctx context.Context, req *v1.UpdateLarkWebhookTemplate_Req) (*v1.UpdateLarkWebhookTemplate_Resp, error) {
	id, err := s.operatorID(ctx)
	if err != nil {
		return nil, err
	}
	in := &notifyv1.UpdateLarkWebhookTemplate_Req{}
	if err := s.bridge(req, in); err != nil {
		return nil, err
	}
	in.OperatorId = id
	out, err := s.notifyClient.LarkWebhookTemplate.UpdateLarkWebhookTemplate(ctx, in)
	if err != nil {
		return nil, err
	}
	resp := &v1.UpdateLarkWebhookTemplate_Resp{}
	return resp, s.bridge(out, resp)
}
func (s *NotificationLarkWebhookTemplateAdminService) PageLarkWebhookTemplateVersions(ctx context.Context, req *v1.PageLarkWebhookTemplateVersions_Req) (*v1.PageLarkWebhookTemplateVersions_Resp, error) {
	in := &notifyv1.PageLarkWebhookTemplateVersions_Req{}
	if err := s.bridge(req, in); err != nil {
		return nil, err
	}
	out, err := s.notifyClient.LarkWebhookTemplate.PageLarkWebhookTemplateVersions(ctx, in)
	if err != nil {
		return nil, err
	}
	resp := &v1.PageLarkWebhookTemplateVersions_Resp{}
	if err := s.bridge(out, resp); err != nil {
		return nil, err
	}
	names, err := s.templateAccountNames(ctx, lo.Map(resp.GetRows(), func(row *v1.PageLarkWebhookTemplateVersions_Resp_LarkWebhookTemplateVersionRow, _ int) int64 {
		return row.GetCreatedById()
	}))
	if err != nil {
		return nil, err
	}
	lo.ForEach(resp.GetRows(), func(row *v1.PageLarkWebhookTemplateVersions_Resp_LarkWebhookTemplateVersionRow, _ int) {
		row.CreatedByName = names[row.GetCreatedById()]
	})
	return resp, nil
}
