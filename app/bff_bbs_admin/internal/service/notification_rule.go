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

type NotificationRuleAdminService struct {
	v1.UnimplementedNotificationRuleAdminServiceServer
	*NotificationAdminSupport
}

func NewNotificationRuleAdminService(notifyClient *rpc.NotifyClient, accountUsecase *usecase.RbacAccountUsecase) *NotificationRuleAdminService {
	return &NotificationRuleAdminService{NotificationAdminSupport: NewNotificationAdminSupport(notifyClient, accountUsecase)}
}

func (s *NotificationRuleAdminService) RegisterGrpc(gs *grpc.Server) {
	v1.RegisterNotificationRuleAdminServiceServer(gs, s)
}

func (s *NotificationRuleAdminService) RegisterHTTP(hs *http.Server) {
	v1.RegisterNotificationRuleAdminServiceHTTPServer(hs, s)
}

func (s *NotificationRuleAdminService) PageStationNotificationRules(ctx context.Context, req *v1.PageStationNotificationRules_Req) (*v1.PageStationNotificationRules_Resp, error) {
	internalReq := &notifyv1.PageStationNotificationRules_Req{}
	if err := s.bridge(req, internalReq); err != nil {
		return nil, err
	}
	result, err := s.notifyClient.Rule.PageStationNotificationRules(ctx, internalReq)
	if err != nil {
		return nil, err
	}
	rows, err := s.notificationRuleRows(ctx, result.GetRows())
	if err != nil {
		return nil, err
	}
	return &v1.PageStationNotificationRules_Resp{Rows: rows, Page: result.GetPage()}, nil
}

func (s *NotificationRuleAdminService) PageEmailNotificationRules(ctx context.Context, req *v1.PageEmailNotificationRules_Req) (*v1.PageEmailNotificationRules_Resp, error) {
	internalReq := &notifyv1.PageEmailNotificationRules_Req{}
	if err := s.bridge(req, internalReq); err != nil {
		return nil, err
	}
	result, err := s.notifyClient.Rule.PageEmailNotificationRules(ctx, internalReq)
	if err != nil {
		return nil, err
	}
	rows, err := s.notificationRuleRows(ctx, result.GetRows())
	if err != nil {
		return nil, err
	}
	return &v1.PageEmailNotificationRules_Resp{Rows: rows, Page: result.GetPage()}, nil
}

func (s *NotificationRuleAdminService) PageTencentSMSNotificationRules(ctx context.Context, req *v1.PageTencentSMSNotificationRules_Req) (*v1.PageTencentSMSNotificationRules_Resp, error) {
	internalReq := &notifyv1.PageTencentSMSNotificationRules_Req{}
	if err := s.bridge(req, internalReq); err != nil {
		return nil, err
	}
	result, err := s.notifyClient.Rule.PageTencentSMSNotificationRules(ctx, internalReq)
	if err != nil {
		return nil, err
	}
	rows, err := s.notificationRuleRows(ctx, result.GetRows())
	if err != nil {
		return nil, err
	}
	return &v1.PageTencentSMSNotificationRules_Resp{Rows: rows, Page: result.GetPage()}, nil
}

func (s *NotificationRuleAdminService) PageLarkWebhookNotificationRules(ctx context.Context, req *v1.PageLarkWebhookNotificationRules_Req) (*v1.PageLarkWebhookNotificationRules_Resp, error) {
	internalReq := &notifyv1.PageLarkWebhookNotificationRules_Req{}
	if err := s.bridge(req, internalReq); err != nil {
		return nil, err
	}
	result, err := s.notifyClient.Rule.PageLarkWebhookNotificationRules(ctx, internalReq)
	if err != nil {
		return nil, err
	}
	rows, err := s.notificationRuleRows(ctx, result.GetRows())
	if err != nil {
		return nil, err
	}
	return &v1.PageLarkWebhookNotificationRules_Resp{Rows: rows, Page: result.GetPage()}, nil
}

func (s *NotificationRuleAdminService) notificationRuleRows(ctx context.Context, rows []*notifyv1.NotificationRuleRow) ([]*v1.NotificationRuleRow, error) {
	ids := lo.FlatMap(rows, func(row *notifyv1.NotificationRuleRow, _ int) []int64 {
		return []int64{row.GetCreatedById(), row.GetUpdatedById()}
	})
	names, err := s.accountNames(ctx, ids)
	if err != nil {
		return nil, err
	}
	return lo.Map(rows, func(row *notifyv1.NotificationRuleRow, _ int) *v1.NotificationRuleRow {
		createdByName, updatedByName := "", ""
		if account := names[row.GetCreatedById()]; account != nil {
			createdByName = account.Name
		}
		if account := names[row.GetUpdatedById()]; account != nil {
			updatedByName = account.Name
		}
		return &v1.NotificationRuleRow{
			Id: row.GetId(), NotificationType: row.GetNotificationType(), Channel: row.GetChannel(), Language: row.GetLanguage(),
			Enabled: row.GetEnabled(), CreatedById: row.GetCreatedById(), CreatedByName: createdByName, CreatedAt: row.GetCreatedAt(),
			UpdatedById: row.GetUpdatedById(), UpdatedByName: updatedByName, UpdatedAt: row.GetUpdatedAt(),
		}
	}), nil
}

func (s *NotificationRuleAdminService) UpdateNotificationRule(ctx context.Context, req *v1.UpdateNotificationRule_Req) (*v1.UpdateNotificationRule_Resp, error) {
	operatorID, err := s.operatorID(ctx)
	if err != nil {
		return nil, err
	}
	internalReq := &notifyv1.UpdateNotificationRule_Req{}
	if err := s.bridge(req, internalReq); err != nil {
		return nil, err
	}
	internalReq.OperatorId = operatorID
	result, err := s.notifyClient.Rule.UpdateNotificationRule(ctx, internalReq)
	if err != nil {
		return nil, err
	}
	resp := &v1.UpdateNotificationRule_Resp{}
	return resp, s.bridge(result, resp)
}
