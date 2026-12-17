package usecase

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	commonenum "common/pkg/enum"
	commonmodel "common/pkg/model"
	utilent "common/pkg/util/ent"
	event "common/proto/gen/common/enums/event/v1"

	"google.golang.org/protobuf/types/known/timestamppb"

	"notify/internal/biz/contract/repository"
	contractrpc "notify/internal/biz/contract/rpc"
	"notify/internal/biz/model"

	"github.com/samber/lo"
)

type EmailAnnouncementUsecase struct {
	logger           *slog.Logger
	tx               utilent.TxFunc
	announcementRepo repository.NotificationEmailAnnouncementRepo
	outboxUsecase    *OutboxUsecase
	userAccountRepo  contractrpc.UserAccountRepo
}

func NewEmailAnnouncementUsecase(
	logger *slog.Logger,
	tx utilent.TxFunc,
	announcementRepo repository.NotificationEmailAnnouncementRepo,
	outboxUsecase *OutboxUsecase,
	userAccountRepo contractrpc.UserAccountRepo,
) *EmailAnnouncementUsecase {
	return &EmailAnnouncementUsecase{
		logger:           logger,
		tx:               tx,
		announcementRepo: announcementRepo,
		outboxUsecase:    outboxUsecase,
		userAccountRepo:  userAccountRepo,
	}
}

type PageEmailAnnouncementsReq struct {
	Page  *commonmodel.PageReq
	Query *PageEmailAnnouncementsQuery
}

type PageEmailAnnouncementsQuery struct {
	Subject       *string
	IsGlobal      *bool
	ScheduledFrom *time.Time
	ScheduledTo   *time.Time
	CreatedFrom   *time.Time
	CreatedTo     *time.Time
}

type PageEmailAnnouncementsResp struct {
	Rows []*model.NotificationEmailAnnouncement
	Page *commonmodel.PageResp
}

func (u *EmailAnnouncementUsecase) Page(ctx context.Context, req *PageEmailAnnouncementsReq) (*PageEmailAnnouncementsResp, error) {
	if req == nil {
		req = &PageEmailAnnouncementsReq{}
	}
	var query *repository.NotificationEmailAnnouncementReq
	if req.Query != nil {
		query = &repository.NotificationEmailAnnouncementReq{
			Subject: req.Query.Subject, IsGlobal: req.Query.IsGlobal,
			ScheduledFrom: req.Query.ScheduledFrom, ScheduledTo: req.Query.ScheduledTo,
			CreatedFrom: req.Query.CreatedFrom, CreatedTo: req.Query.CreatedTo,
		}
	}
	result, err := u.announcementRepo.Page(ctx, query, req.Page)
	if err != nil {
		return nil, err
	}
	return &PageEmailAnnouncementsResp{Rows: result.Rows, Page: result.Page}, nil
}

type CreateEmailAnnouncementReq struct {
	IsGlobal    bool
	UserIDs     []int64
	Subject     string
	HTMLBody    string
	ScheduledAt *time.Time
	OperatorID  int64
}

func (u *EmailAnnouncementUsecase) Create(ctx context.Context, req *CreateEmailAnnouncementReq) (*model.NotificationEmailAnnouncement, error) {
	if req == nil || req.OperatorID <= 0 || strings.TrimSpace(req.Subject) == "" || strings.TrimSpace(req.HTMLBody) == "" || req.IsGlobal == (len(req.UserIDs) > 0) {
		return nil, errors.New("email announcement requires a subject and body, and exactly one audience")
	}
	if req.ScheduledAt != nil && !req.ScheduledAt.After(time.Now()) {
		return nil, errors.New("email announcement send time must be in the future")
	}
	scheduledAt := req.ScheduledAt
	if scheduledAt == nil {
		now := time.Now()
		scheduledAt = &now
	}
	var announcement *model.NotificationEmailAnnouncement
	var eventID string
	err := u.tx(ctx, func(txCtx context.Context) error {
		var err error
		announcement, err = u.announcementRepo.Create(txCtx, &model.NotificationEmailAnnouncement{
			IsGlobal: req.IsGlobal, UserIDs: lo.Uniq(req.UserIDs), Subject: req.Subject, HTMLBody: req.HTMLBody,
			ScheduledAt: scheduledAt, CreatedByID: req.OperatorID,
		})
		if err != nil {
			return err
		}
		eventID = fmt.Sprintf("email_announcement_schedule:%d", announcement.ID)
		return u.outboxUsecase.Enqueue(txCtx, []*event.Event{{
			EventId:                eventID,
			BusinessIdempotencyKey: fmt.Sprintf("notify.email-announcement.schedule:%d", announcement.ID),
			Subject:                commonenum.EventSubjectMap.MustToProto(commonenum.EventSubjectNotifyEmailAnnouncementSchedule),
			Payload: &event.Event_NotifyEmailAnnouncementSchedule{NotifyEmailAnnouncementSchedule: &event.NotifyEmailAnnouncementSchedulePayload{
				EmailAnnouncementId: announcement.ID, OperatorId: req.OperatorID, ScheduledAt: timestamppb.New(*scheduledAt),
			}},
		}})
	})
	if err != nil {
		if u.logger != nil {
			u.logger.ErrorContext(ctx, "failed to create email announcement", slog.Any("error", err))
		}
		return nil, err
	}
	return announcement, nil
}

type DeliverEmailAnnouncementReq struct {
	ID int64
}

func (u *EmailAnnouncementUsecase) Deliver(ctx context.Context, req *DeliverEmailAnnouncementReq) (*model.NotificationEmailAnnouncement, error) {
	if req == nil || req.ID <= 0 {
		return nil, errors.New("email announcement ID is required")
	}
	var announcement *model.NotificationEmailAnnouncement
	err := u.tx(ctx, func(txCtx context.Context) error {
		var err error
		announcement, err = u.announcementRepo.Get(txCtx, &repository.NotificationEmailAnnouncementReq{ID: &req.ID})
		if err != nil || announcement == nil {
			return err
		}

		if announcement.IsGlobal {
			return u.enqueueGlobalRecipients(txCtx, announcement)
		}
		return u.enqueueSelectedRecipients(txCtx, announcement)
	})
	if err != nil {
		return nil, err
	}
	return announcement, nil
}

// enqueueGlobalRecipients keeps each page read and outbox write in Deliver's transaction.
func (u *EmailAnnouncementUsecase) enqueueGlobalRecipients(ctx context.Context, announcement *model.NotificationEmailAnnouncement) error {
	const batchSize = int64(1000)
	var afterID int64
	for {
		accounts, err := u.userAccountRepo.PageNormalAccountsWithEmail(ctx, afterID, &commonmodel.PageReq{Page: 1, Size: batchSize})
		if err != nil {
			return err
		}
		if len(accounts) == 0 {
			return nil
		}
		events := make([]*event.Event, 0, len(accounts))
		for _, account := range accounts {
			if account == nil || account.ID <= 0 {
				continue
			}
			if strings.TrimSpace(account.Email) == "" {
				if u.logger != nil {
					u.logger.WarnContext(ctx, "skipping email announcement recipient without an email address", slog.Int64("batch_id", announcement.ID), slog.Int64("receiver_id", account.ID))
				}
				continue
			}
			events = append(events, &event.Event{
				EventId:                fmt.Sprintf("email_announcement:%d:%d", announcement.ID, account.ID),
				BusinessIdempotencyKey: fmt.Sprintf("notify.email-announcement.delivery:%d:%d", announcement.ID, account.ID),
				Subject:                commonenum.EventSubjectMap.MustToProto(commonenum.EventSubjectNotifyEmailAnnouncementDeliver),
				Payload: &event.Event_NotifyEmailAnnouncementDelivery{NotifyEmailAnnouncementDelivery: &event.NotifyEmailAnnouncementDeliveryPayload{
					EmailAnnouncementId: announcement.ID, ReceiverId: account.ID, ReceiverEmail: account.Email,
				}},
			})
		}
		if accounts[len(accounts)-1] == nil || accounts[len(accounts)-1].ID <= afterID {
			return fmt.Errorf("user account cursor did not advance after id %d", afterID)
		}
		afterID = accounts[len(accounts)-1].ID
		if len(events) > 0 {
			if err := u.outboxUsecase.Enqueue(ctx, events); err != nil {
				return err
			}
		}
		if int64(len(accounts)) < batchSize {
			return nil
		}
	}
}

func (u *EmailAnnouncementUsecase) enqueueSelectedRecipients(ctx context.Context, announcement *model.NotificationEmailAnnouncement) error {
	for _, userIDs := range lo.Chunk(lo.Uniq(announcement.UserIDs), 1000) {
		accountsByID, err := u.userAccountRepo.MapAccounts(ctx, userIDs)
		if err != nil {
			return err
		}
		events := make([]*event.Event, 0, len(userIDs))
		for _, userID := range userIDs {
			account := accountsByID[userID]
			if account == nil {
				if u.logger != nil {
					u.logger.WarnContext(ctx, "skipping email announcement recipient that no longer exists", slog.Int64("batch_id", announcement.ID), slog.Int64("receiver_id", userID))
				}
				continue
			}
			if strings.TrimSpace(account.Email) == "" {
				if u.logger != nil {
					u.logger.WarnContext(ctx, "skipping email announcement recipient without an email address", slog.Int64("batch_id", announcement.ID), slog.Int64("receiver_id", account.ID))
				}
				continue
			}
			events = append(events, &event.Event{
				EventId:                fmt.Sprintf("email_announcement:%d:%d", announcement.ID, account.ID),
				BusinessIdempotencyKey: fmt.Sprintf("notify.email-announcement.delivery:%d:%d", announcement.ID, account.ID),
				Subject:                commonenum.EventSubjectMap.MustToProto(commonenum.EventSubjectNotifyEmailAnnouncementDeliver),
				Payload: &event.Event_NotifyEmailAnnouncementDelivery{NotifyEmailAnnouncementDelivery: &event.NotifyEmailAnnouncementDeliveryPayload{
					EmailAnnouncementId: announcement.ID, ReceiverId: account.ID, ReceiverEmail: account.Email,
				}},
			})
		}
		if len(events) > 0 {
			if err := u.outboxUsecase.Enqueue(ctx, events); err != nil {
				return err
			}
		}
	}
	return nil
}
