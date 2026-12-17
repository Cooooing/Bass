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

type NotificationEmailTemplateAdminService struct {
	v1.UnimplementedNotificationEmailTemplateAdminServiceServer
	*NotificationTemplateSupport
}

func NewNotificationEmailTemplateAdminService(client *rpc.NotifyClient, accounts *usecase.RbacAccountUsecase) *NotificationEmailTemplateAdminService {
	return &NotificationEmailTemplateAdminService{NotificationTemplateSupport: NewNotificationTemplateSupport(client, accounts)}
}
func (s *NotificationEmailTemplateAdminService) RegisterGrpc(gs *grpc.Server) {
	v1.RegisterNotificationEmailTemplateAdminServiceServer(gs, s)
}
func (s *NotificationEmailTemplateAdminService) RegisterHTTP(hs *http.Server) {
	v1.RegisterNotificationEmailTemplateAdminServiceHTTPServer(hs, s)
}

func (s *NotificationEmailTemplateAdminService) PageEmailTemplates(ctx context.Context, req *v1.PageEmailTemplates_Req) (*v1.PageEmailTemplates_Resp, error) {
	in := &notifyv1.PageEmailTemplates_Req{}
	if err := s.bridge(req, in); err != nil {
		return nil, err
	}
	out, err := s.notifyClient.EmailTemplate.PageEmailTemplates(ctx, in)
	if err != nil {
		return nil, err
	}
	resp := &v1.PageEmailTemplates_Resp{}
	if err := s.bridge(out, resp); err != nil {
		return nil, err
	}
	names, err := s.templateAccountNames(ctx, lo.FlatMap(resp.GetRows(), func(row *v1.PageEmailTemplates_Resp_EmailTemplateRow, _ int) []int64 {
		return []int64{row.GetCreatedById(), row.GetUpdatedById()}
	}))
	if err != nil {
		return nil, err
	}
	lo.ForEach(resp.GetRows(), func(row *v1.PageEmailTemplates_Resp_EmailTemplateRow, _ int) {
		row.CreatedByName = names[row.GetCreatedById()]
		row.UpdatedByName = names[row.GetUpdatedById()]
	})
	return resp, nil
}
func (s *NotificationEmailTemplateAdminService) UpdateEmailTemplate(ctx context.Context, req *v1.UpdateEmailTemplate_Req) (*v1.UpdateEmailTemplate_Resp, error) {
	id, err := s.operatorID(ctx)
	if err != nil {
		return nil, err
	}
	in := &notifyv1.UpdateEmailTemplate_Req{}
	if err := s.bridge(req, in); err != nil {
		return nil, err
	}
	in.OperatorId = id
	out, err := s.notifyClient.EmailTemplate.UpdateEmailTemplate(ctx, in)
	if err != nil {
		return nil, err
	}
	resp := &v1.UpdateEmailTemplate_Resp{}
	return resp, s.bridge(out, resp)
}
func (s *NotificationEmailTemplateAdminService) PageEmailTemplateVersions(ctx context.Context, req *v1.PageEmailTemplateVersions_Req) (*v1.PageEmailTemplateVersions_Resp, error) {
	in := &notifyv1.PageEmailTemplateVersions_Req{}
	if err := s.bridge(req, in); err != nil {
		return nil, err
	}
	out, err := s.notifyClient.EmailTemplate.PageEmailTemplateVersions(ctx, in)
	if err != nil {
		return nil, err
	}
	resp := &v1.PageEmailTemplateVersions_Resp{}
	if err := s.bridge(out, resp); err != nil {
		return nil, err
	}
	names, err := s.templateAccountNames(ctx, lo.Map(resp.GetRows(), func(row *v1.PageEmailTemplateVersions_Resp_EmailTemplateVersionRow, _ int) int64 {
		return row.GetCreatedById()
	}))
	if err != nil {
		return nil, err
	}
	lo.ForEach(resp.GetRows(), func(row *v1.PageEmailTemplateVersions_Resp_EmailTemplateVersionRow, _ int) {
		row.CreatedByName = names[row.GetCreatedById()]
	})
	return resp, nil
}
