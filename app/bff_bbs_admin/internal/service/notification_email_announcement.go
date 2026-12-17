package service

import (
	"context"
	"strings"

	"common/pkg/apperror"
	"common/pkg/client/rpc"
	v1 "common/proto/gen/bff_bbs_admin/notification/v1"
	cerrors "common/proto/gen/common/errors/v1"
	notifyv1 "common/proto/gen/notify/v1"

	"bff_bbs_admin/internal/biz/usecase"

	"github.com/go-kratos/kratos/v3/transport/grpc"
	"github.com/go-kratos/kratos/v3/transport/http"
	"github.com/samber/lo"
)

type NotificationEmailAnnouncementAdminService struct {
	v1.UnimplementedNotificationEmailAnnouncementAdminServiceServer
	*NotificationAdminSupport
	platformClient *rpc.PlatformClient
}

func NewNotificationEmailAnnouncementAdminService(notifyClient *rpc.NotifyClient, accountUsecase *usecase.RbacAccountUsecase, platformClient *rpc.PlatformClient) *NotificationEmailAnnouncementAdminService {
	return &NotificationEmailAnnouncementAdminService{NotificationAdminSupport: NewNotificationAdminSupport(notifyClient, accountUsecase), platformClient: platformClient}
}

func (s *NotificationEmailAnnouncementAdminService) RegisterGrpc(gs *grpc.Server) {
	v1.RegisterNotificationEmailAnnouncementAdminServiceServer(gs, s)
}

func (s *NotificationEmailAnnouncementAdminService) RegisterHTTP(hs *http.Server) {
	v1.RegisterNotificationEmailAnnouncementAdminServiceHTTPServer(hs, s)
}

func (s *NotificationEmailAnnouncementAdminService) PageEmailAnnouncements(ctx context.Context, req *v1.PageEmailAnnouncements_Req) (*v1.PageEmailAnnouncements_Resp, error) {
	internalReq := &notifyv1.PageEmailAnnouncements_Req{}
	if err := s.bridge(req, internalReq); err != nil {
		return nil, err
	}
	result, err := s.notifyClient.EmailAnnouncement.PageEmailAnnouncements(ctx, internalReq)
	if err != nil {
		return nil, err
	}
	resp := &v1.PageEmailAnnouncements_Resp{}
	if err := s.bridge(result, resp); err != nil {
		return nil, err
	}
	ids := lo.FlatMap(resp.GetRows(), func(row *v1.NotificationEmailAnnouncementRow, _ int) []int64 {
		return append([]int64{row.GetCreatedById()}, row.GetUserIds()...)
	})
	accounts, err := s.accountNames(ctx, ids)
	if err != nil {
		return nil, err
	}
	avatarURLs, err := s.accountAvatarURLs(ctx, s.platformClient, accounts)
	if err != nil {
		return nil, err
	}
	lo.ForEach(resp.GetRows(), func(row *v1.NotificationEmailAnnouncementRow, _ int) {
		if account := accounts[row.GetCreatedById()]; account != nil {
			row.CreatedByName = account.Name
		}
		row.Recipients = lo.Map(row.GetUserIds(), func(id int64, _ int) *v1.NotificationEmailAnnouncementRecipient {
			account := accounts[id]
			recipient := &v1.NotificationEmailAnnouncementRecipient{Id: id}
			if account != nil {
				recipient.Name = account.Name
				if account.Nickname != nil {
					recipient.Nickname = *account.Nickname
				}
				if account.Email != nil {
					recipient.Email = *account.Email
				}
				if account.AvatarAssetID != nil {
					recipient.AvatarUrl = avatarURLs[*account.AvatarAssetID]
				}
			}
			return recipient
		})
	})
	return resp, nil
}

func (s *NotificationEmailAnnouncementAdminService) CreateEmailAnnouncement(ctx context.Context, req *v1.CreateEmailAnnouncement_Req) (*v1.CreateEmailAnnouncement_Resp, error) {
	operatorID, err := s.operatorID(ctx)
	if err != nil {
		return nil, err
	}
	if !req.GetIsGlobal() {
		accounts, err := s.accountUsecase.MapAccounts(ctx, lo.Uniq(req.GetUserIds()))
		if err != nil {
			return nil, err
		}
		valid := len(req.GetUserIds()) > 0 && lo.EveryBy(req.GetUserIds(), func(id int64) bool {
			account := accounts[id]
			return account != nil && account.Email != nil && strings.TrimSpace(*account.Email) != ""
		})
		if !valid {
			return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
		}
	}
	internalReq := &notifyv1.CreateEmailAnnouncement_Req{}
	if err := s.bridge(req, internalReq); err != nil {
		return nil, err
	}
	internalReq.OperatorId = operatorID
	result, err := s.notifyClient.EmailAnnouncement.CreateEmailAnnouncement(ctx, internalReq)
	if err != nil {
		return nil, err
	}
	resp := &v1.CreateEmailAnnouncement_Resp{}
	if err := s.bridge(result, resp); err != nil {
		return nil, err
	}
	if row := resp.GetRow(); row != nil {
		if account, err := s.accountNames(ctx, []int64{row.GetCreatedById()}); err == nil {
			if item := account[row.GetCreatedById()]; item != nil {
				row.CreatedByName = item.Name
			}
		}
	}
	return resp, nil
}
