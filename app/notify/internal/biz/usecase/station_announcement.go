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

	"notify/internal/biz/contract/repository"
	contractrpc "notify/internal/biz/contract/rpc"
	"notify/internal/biz/model"

	"github.com/samber/lo"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type StationAnnouncementUsecase struct {
	logger           *slog.Logger
	tx               utilent.TxFunc
	announcementRepo repository.NotificationStationAnnouncementRepo
	outboxUsecase    *OutboxUsecase
	userAccountRepo  contractrpc.UserAccountRepo
}

func NewStationAnnouncementUsecase(
	logger *slog.Logger,
	tx utilent.TxFunc,
	announcementRepo repository.NotificationStationAnnouncementRepo,
	outboxUsecase *OutboxUsecase,
	userAccountRepo contractrpc.UserAccountRepo,
) *StationAnnouncementUsecase {
	return &StationAnnouncementUsecase{
		logger:           logger,
		tx:               tx,
		announcementRepo: announcementRepo,
		outboxUsecase:    outboxUsecase,
		userAccountRepo:  userAccountRepo,
	}
}

type PageStationAnnouncementsReq struct {
	Page  *commonmodel.PageReq
	Query *PageStationAnnouncementsQuery
}

type PageStationAnnouncementsQuery struct {
	Title         *string
	IsGlobal      *bool
	ScheduledFrom *time.Time
	ScheduledTo   *time.Time
	CreatedFrom   *time.Time
	CreatedTo     *time.Time
}

type PageStationAnnouncementsResp struct {
	Rows []*model.NotificationStationAnnouncement
	Page *commonmodel.PageResp
}

func (u *StationAnnouncementUsecase) Page(ctx context.Context, req *PageStationAnnouncementsReq) (*PageStationAnnouncementsResp, error) {
	if req == nil {
		req = &PageStationAnnouncementsReq{}
	}
	var query *repository.NotificationStationAnnouncementReq
	if req.Query != nil {
		query = &repository.NotificationStationAnnouncementReq{
			Title: req.Query.Title, IsGlobal: req.Query.IsGlobal,
			ScheduledFrom: req.Query.ScheduledFrom, ScheduledTo: req.Query.ScheduledTo,
			CreatedFrom: req.Query.CreatedFrom, CreatedTo: req.Query.CreatedTo,
		}
	}
	result, err := u.announcementRepo.Page(ctx, query, req.Page)
	if err != nil {
		return nil, err
	}
	return &PageStationAnnouncementsResp{Rows: result.Rows, Page: result.Page}, nil
}

type CreateStationAnnouncementReq struct {
	IsGlobal    bool
	UserIDs     []int64
	Title       string
	Content     string
	ScheduledAt *time.Time
	OperatorID  int64
}

func (u *StationAnnouncementUsecase) Create(ctx context.Context, req *CreateStationAnnouncementReq) (*model.NotificationStationAnnouncement, error) {
	if req == nil || req.OperatorID <= 0 || strings.TrimSpace(req.Title) == "" || strings.TrimSpace(req.Content) == "" || req.IsGlobal == (len(req.UserIDs) > 0) {
		return nil, errors.New("announcement requires a title and body, and exactly one audience")
	}
	if req.ScheduledAt != nil && !req.ScheduledAt.After(time.Now()) {
		return nil, errors.New("announcement send time must be in the future")
	}
	scheduledAt := req.ScheduledAt
	if scheduledAt == nil {
		now := time.Now()
		scheduledAt = &now
	}
	userIDs := lo.Uniq(req.UserIDs)
	var announcement *model.NotificationStationAnnouncement
	var eventID string
	err := u.tx(ctx, func(txCtx context.Context) error {
		var err error
		announcement, err = u.announcementRepo.Create(txCtx, &model.NotificationStationAnnouncement{
			IsGlobal: req.IsGlobal, UserIDs: userIDs, Title: req.Title, Content: req.Content,
			ScheduledAt: scheduledAt, CreatedByID: req.OperatorID,
		})
		if err != nil {
			return err
		}
		eventID = fmt.Sprintf("station_announcement_schedule:%d", announcement.ID)
		return u.outboxUsecase.Enqueue(txCtx, []*event.Event{{
			EventId:                eventID,
			BusinessIdempotencyKey: fmt.Sprintf("notify.station-announcement.schedule:%d", announcement.ID),
			Subject:                commonenum.EventSubjectMap.MustToProto(commonenum.EventSubjectNotifyStationAnnouncementSchedule),
			Payload: &event.Event_NotifyStationAnnouncementSchedule{NotifyStationAnnouncementSchedule: &event.NotifyStationAnnouncementSchedulePayload{
				StationAnnouncementId: announcement.ID, OperatorId: req.OperatorID, ScheduledAt: timestamppb.New(*scheduledAt),
			}},
		}})
	})
	if err != nil {
		if u.logger != nil {
			u.logger.ErrorContext(ctx, "failed to create station announcement", slog.Any("error", err))
		}
		return nil, err
	}
	return announcement, nil
}

type DeliverStationAnnouncementReq struct {
	ID int64
}

func (u *StationAnnouncementUsecase) Deliver(ctx context.Context, req *DeliverStationAnnouncementReq) (*model.NotificationStationAnnouncement, error) {
	if req == nil || req.ID <= 0 {
		return nil, errors.New("station announcement ID is required")
	}
	var announcement *model.NotificationStationAnnouncement
	err := u.tx(ctx, func(txCtx context.Context) error {
		var err error
		announcement, err = u.announcementRepo.Get(txCtx, &repository.NotificationStationAnnouncementReq{ID: &req.ID})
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
func (u *StationAnnouncementUsecase) enqueueGlobalRecipients(ctx context.Context, announcement *model.NotificationStationAnnouncement) error {
	const batchSize = int64(1000)
	var afterID int64
	for {
		accounts, err := u.userAccountRepo.PageNormalAccounts(ctx, afterID, &commonmodel.PageReq{Page: 1, Size: batchSize})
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
			events = append(events, &event.Event{
				EventId:                fmt.Sprintf("station_announcement:%d:%d", announcement.ID, account.ID),
				BusinessIdempotencyKey: fmt.Sprintf("notify.station-announcement.delivery:%d:%d", announcement.ID, account.ID),
				Subject:                commonenum.EventSubjectMap.MustToProto(commonenum.EventSubjectNotifyStationAnnouncementDeliver),
				Payload: &event.Event_NotifyStationAnnouncementDelivery{NotifyStationAnnouncementDelivery: &event.NotifyStationAnnouncementDeliveryPayload{
					StationAnnouncementId: announcement.ID, ReceiverId: account.ID,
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

func (u *StationAnnouncementUsecase) enqueueSelectedRecipients(ctx context.Context, announcement *model.NotificationStationAnnouncement) error {
	for _, userIDs := range lo.Chunk(lo.Filter(lo.Uniq(announcement.UserIDs), func(userID int64, _ int) bool { return userID > 0 }), 1000) {
		events := make([]*event.Event, 0, len(userIDs))
		for _, userID := range userIDs {
			events = append(events, &event.Event{
				EventId:                fmt.Sprintf("station_announcement:%d:%d", announcement.ID, userID),
				BusinessIdempotencyKey: fmt.Sprintf("notify.station-announcement.delivery:%d:%d", announcement.ID, userID),
				Subject:                commonenum.EventSubjectMap.MustToProto(commonenum.EventSubjectNotifyStationAnnouncementDeliver),
				Payload: &event.Event_NotifyStationAnnouncementDelivery{NotifyStationAnnouncementDelivery: &event.NotifyStationAnnouncementDeliveryPayload{
					StationAnnouncementId: announcement.ID, ReceiverId: userID,
				}},
			})
		}
		if err := u.outboxUsecase.Enqueue(ctx, events); err != nil {
			return err
		}
	}
	return nil
}
