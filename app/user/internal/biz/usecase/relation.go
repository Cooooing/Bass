package usecase

import (
	"common/pkg/constant"
	commonmodel "common/pkg/model"
	utilent "common/pkg/util/ent"
	cerrors "common/proto/gen/common/errors/v1"
	"context"
	"log/slog"

	contractrepository "user/internal/biz/contract/repository"

	"common/pkg/apperror"
	commonevent "common/proto/gen/common/enums/event/v1"

	"user/internal/biz/model"
	"user/internal/enum"
)

type RelationUsecase struct {
	logger        *slog.Logger
	tx            utilent.TxFunc
	relationRepo  contractrepository.RelationRepo
	accountRepo   contractrepository.AccountRepo
	outboxRepo    contractrepository.OutboxEventRepo
	outboxUsecase *OutboxUsecase
}

func NewRelationUsecase(
	logger *slog.Logger,
	tx utilent.TxFunc,
	relationRepo contractrepository.RelationRepo,
	accountRepo contractrepository.AccountRepo,
	outboxRepo contractrepository.OutboxEventRepo,
	outboxUsecase *OutboxUsecase,
) (*RelationUsecase, error) {
	return &RelationUsecase{
		logger:        logger,
		tx:            tx,
		relationRepo:  relationRepo,
		accountRepo:   accountRepo,
		outboxRepo:    outboxRepo,
		outboxUsecase: outboxUsecase,
	}, nil
}

type FollowRelationReq struct {
	ActorID  int64
	TargetID int64
}

func (d *RelationUsecase) Follow(ctx context.Context, req *FollowRelationReq) error {
	if req.ActorID <= 0 || req.TargetID <= 0 {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RELATION_INVALID)
	}
	if req.ActorID == req.TargetID {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_SELF_OPERATION_NOT_ALLOWED)
	}
	var outboxEvent *model.OutboxEvent
	err := d.tx(ctx, func(ctx context.Context) error {
		if err := d.ensureNormalAccounts(ctx, req.ActorID, req.TargetID); err != nil {
			return err
		}
		statuses, err := d.MapStatus(ctx, &MapRelationStatusReq{
			ActorID:   req.ActorID,
			TargetIDs: []int64{req.TargetID},
		})
		if err != nil {
			return err
		}
		if status := statuses[req.TargetID]; status != nil && (status.Blocking || status.BlockedBy) {
			return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_ACCOUNT_NOT_FOUND)
		}
		exists, err := d.relationRepo.Exists(ctx, &contractrepository.RelationGetReq{
			ActorID:  &req.ActorID,
			TargetID: &req.TargetID,
			Type:     new(enum.RelationTypeFollow),
		})
		if err != nil {
			return err
		}
		if exists {
			return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RELATION_ALREADY_EXISTS)
		}
		if _, err = d.relationRepo.Create(ctx, &model.Relation{
			ActorID:  req.ActorID,
			TargetID: req.TargetID,
			Type:     enum.RelationTypeFollow,
		}); err != nil {
			return err
		}
		if _, err = d.accountRepo.AddStat(ctx, &contractrepository.AccountAddStatReq{
			UserID:   req.ActorID,
			StatType: enum.AccountStatTypeFollow,
			Num:      1,
		}); err != nil {
			return err
		}
		if _, err = d.accountRepo.AddStat(ctx, &contractrepository.AccountAddStatReq{
			UserID:   req.TargetID,
			StatType: enum.AccountStatTypeFollower,
			Num:      1,
		}); err != nil {
			return err
		}
		outboxEvent, err = d.outboxRepo.Save(ctx, &contractrepository.OutboxEventSave{
			Event: &commonevent.Event{
				Subject: commonevent.EventSubject_EVENT_SUBJECT_USER_FOLLOW,
				Payload: &commonevent.Event_UserFollow{
					UserFollow: &commonevent.UserFollowPayload{
						SenderId:   req.ActorID,
						FollowedId: req.TargetID,
					},
				},
			},
		})
		return err
	})
	if err != nil {
		return err
	}
	if outboxEvent != nil {
		if _, err := d.outboxUsecase.Publish(ctx, &PublishOutboxEventReq{
			ID: outboxEvent.ID,
		}); err != nil {
			d.logger.WarnContext(ctx, "publish outbox event best effort failed", constant.LogFieldEventID, outboxEvent.EventID, constant.LogFieldErr, err)
		}
	}
	return nil
}

type UnfollowRelationReq struct {
	ActorID  int64
	TargetID int64
}

func (d *RelationUsecase) Unfollow(ctx context.Context, req *UnfollowRelationReq) error {
	if req.ActorID <= 0 || req.TargetID <= 0 {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RELATION_INVALID)
	}
	if req.ActorID == req.TargetID {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_SELF_OPERATION_NOT_ALLOWED)
	}
	var outboxEvent *model.OutboxEvent
	err := d.tx(ctx, func(ctx context.Context) error {
		if _, err := d.accountRepo.Get(ctx, &contractrepository.AccountGetReq{UserID: &req.ActorID}); err != nil {
			return err
		}
		if _, err := d.accountRepo.Get(ctx, &contractrepository.AccountGetReq{UserID: &req.TargetID}); err != nil {
			return err
		}
		exists, err := d.relationRepo.Exists(ctx, &contractrepository.RelationGetReq{
			ActorID:  &req.ActorID,
			TargetID: &req.TargetID,
			Type:     new(enum.RelationTypeFollow),
		})
		if err != nil {
			return err
		}
		if !exists {
			return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RELATION_NOT_FOUND)
		}
		deleted, err := d.relationRepo.Delete(ctx, &contractrepository.RelationDeleteReq{
			ActorID:  req.ActorID,
			TargetID: req.TargetID,
			Type:     enum.RelationTypeFollow,
		})
		if err != nil {
			return err
		}
		if deleted == 0 {
			return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RELATION_NOT_FOUND)
		}
		if _, err = d.accountRepo.AddStat(ctx, &contractrepository.AccountAddStatReq{
			UserID:   req.ActorID,
			StatType: enum.AccountStatTypeFollow,
			Num:      -1,
		}); err != nil {
			return err
		}
		if _, err = d.accountRepo.AddStat(ctx, &contractrepository.AccountAddStatReq{
			UserID:   req.TargetID,
			StatType: enum.AccountStatTypeFollower,
			Num:      -1,
		}); err != nil {
			return err
		}
		outboxEvent, err = d.outboxRepo.Save(ctx, &contractrepository.OutboxEventSave{
			Event: &commonevent.Event{
				Subject: commonevent.EventSubject_EVENT_SUBJECT_USER_UNFOLLOW,
				Payload: &commonevent.Event_UserUnfollow{
					UserUnfollow: &commonevent.UserUnfollowPayload{
						SenderId:   req.ActorID,
						FollowedId: req.TargetID,
					},
				},
			},
		})
		return err
	})
	if err != nil {
		return err
	}
	if outboxEvent != nil {
		if _, err := d.outboxUsecase.Publish(ctx, &PublishOutboxEventReq{
			ID: outboxEvent.ID,
		}); err != nil {
			d.logger.WarnContext(ctx, "publish outbox event best effort failed", constant.LogFieldEventID, outboxEvent.EventID, constant.LogFieldErr, err)
		}
	}
	return nil
}

type BlockRelationReq struct {
	ActorID  int64
	TargetID int64
}

func (d *RelationUsecase) Block(ctx context.Context, req *BlockRelationReq) error {
	if req.ActorID <= 0 || req.TargetID <= 0 {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RELATION_INVALID)
	}
	if req.ActorID == req.TargetID {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_SELF_OPERATION_NOT_ALLOWED)
	}
	var outboxEvent *model.OutboxEvent
	err := d.tx(ctx, func(ctx context.Context) error {
		if err := d.ensureNormalAccounts(ctx, req.ActorID, req.TargetID); err != nil {
			return err
		}
		exists, err := d.relationRepo.Exists(ctx, &contractrepository.RelationGetReq{
			ActorID:  &req.ActorID,
			TargetID: &req.TargetID,
			Type:     new(enum.RelationTypeBlock),
		})
		if err != nil {
			return err
		}
		if exists {
			return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RELATION_ALREADY_EXISTS)
		}
		if _, err = d.relationRepo.Create(ctx, &model.Relation{
			ActorID:  req.ActorID,
			TargetID: req.TargetID,
			Type:     enum.RelationTypeBlock,
		}); err != nil {
			return err
		}
		if err = d.removeFollowForBlock(ctx, req.ActorID, req.TargetID); err != nil {
			return err
		}
		outboxEvent, err = d.outboxRepo.Save(ctx, &contractrepository.OutboxEventSave{
			Event: &commonevent.Event{
				Subject: commonevent.EventSubject_EVENT_SUBJECT_USER_BLOCK,
				Payload: &commonevent.Event_UserBlock{
					UserBlock: &commonevent.UserBlockPayload{
						SenderId:  req.ActorID,
						BlockedId: req.TargetID,
					},
				},
			},
		})
		return err
	})
	if err != nil {
		return err
	}
	if outboxEvent != nil {
		if _, err := d.outboxUsecase.Publish(ctx, &PublishOutboxEventReq{
			ID: outboxEvent.ID,
		}); err != nil {
			d.logger.WarnContext(ctx, "publish outbox event best effort failed", constant.LogFieldEventID, outboxEvent.EventID, constant.LogFieldErr, err)
		}
	}
	return nil
}

func (d *RelationUsecase) ensureNormalAccounts(ctx context.Context, actorID int64, targetID int64) error {
	actor, err := d.accountRepo.Get(ctx, &contractrepository.AccountGetReq{UserID: &actorID})
	if err != nil {
		return err
	}
	target, err := d.accountRepo.Get(ctx, &contractrepository.AccountGetReq{UserID: &targetID})
	if err != nil {
		return err
	}
	if actor == nil || target == nil || actor.Status == nil || target.Status == nil ||
		*actor.Status != enum.AccountStatusNormal || *target.Status != enum.AccountStatusNormal {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_ACCOUNT_NOT_FOUND)
	}
	return nil
}

func (d *RelationUsecase) removeFollowForBlock(ctx context.Context, actorID int64, targetID int64) error {
	follow := enum.RelationTypeFollow
	for _, pair := range [][2]int64{{actorID, targetID}, {targetID, actorID}} {
		deleted, err := d.relationRepo.Delete(ctx, &contractrepository.RelationDeleteReq{
			ActorID:  pair[0],
			TargetID: pair[1],
			Type:     follow,
		})
		if err != nil {
			return err
		}
		if deleted == 0 {
			continue
		}
		if _, err = d.accountRepo.AddStat(ctx, &contractrepository.AccountAddStatReq{UserID: pair[0], StatType: enum.AccountStatTypeFollow, Num: -1}); err != nil {
			return err
		}
		if _, err = d.accountRepo.AddStat(ctx, &contractrepository.AccountAddStatReq{UserID: pair[1], StatType: enum.AccountStatTypeFollower, Num: -1}); err != nil {
			return err
		}
	}
	return nil
}

type UnblockRelationReq struct {
	ActorID  int64
	TargetID int64
}

func (d *RelationUsecase) Unblock(ctx context.Context, req *UnblockRelationReq) error {
	if req.ActorID <= 0 || req.TargetID <= 0 {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RELATION_INVALID)
	}
	if req.ActorID == req.TargetID {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_SELF_OPERATION_NOT_ALLOWED)
	}
	var outboxEvent *model.OutboxEvent
	err := d.tx(ctx, func(ctx context.Context) error {
		if _, err := d.accountRepo.Get(ctx, &contractrepository.AccountGetReq{UserID: &req.ActorID}); err != nil {
			return err
		}
		if _, err := d.accountRepo.Get(ctx, &contractrepository.AccountGetReq{UserID: &req.TargetID}); err != nil {
			return err
		}
		exists, err := d.relationRepo.Exists(ctx, &contractrepository.RelationGetReq{
			ActorID:  &req.ActorID,
			TargetID: &req.TargetID,
			Type:     new(enum.RelationTypeBlock),
		})
		if err != nil {
			return err
		}
		if !exists {
			return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RELATION_NOT_FOUND)
		}
		deleted, err := d.relationRepo.Delete(ctx, &contractrepository.RelationDeleteReq{
			ActorID:  req.ActorID,
			TargetID: req.TargetID,
			Type:     enum.RelationTypeBlock,
		})
		if err != nil {
			return err
		}
		if deleted == 0 {
			return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RELATION_NOT_FOUND)
		}
		outboxEvent, err = d.outboxRepo.Save(ctx, &contractrepository.OutboxEventSave{
			Event: &commonevent.Event{
				Subject: commonevent.EventSubject_EVENT_SUBJECT_USER_UNBLOCK,
				Payload: &commonevent.Event_UserUnblock{
					UserUnblock: &commonevent.UserUnblockPayload{
						SenderId:    req.ActorID,
						UnblockedId: req.TargetID,
					},
				},
			},
		})
		return err
	})
	if err != nil {
		return err
	}
	if outboxEvent != nil {
		if _, err := d.outboxUsecase.Publish(ctx, &PublishOutboxEventReq{
			ID: outboxEvent.ID,
		}); err != nil {
			d.logger.WarnContext(ctx, "publish outbox event best effort failed", constant.LogFieldEventID, outboxEvent.EventID, constant.LogFieldErr, err)
		}
	}
	return nil
}

type ListFollowingRelationsReq struct {
	Page            *commonmodel.PageReq
	ActorID         int64
	ExcludedUserIDs []int64
}

type ListFollowingRelationsResp struct {
	Rows []*model.Relation
	Page *commonmodel.PageResp
}

func (d *RelationUsecase) ListFollowing(ctx context.Context, req *ListFollowingRelationsReq) (*ListFollowingRelationsResp, error) {
	pageResp, err := d.relationRepo.Page(ctx, &contractrepository.RelationPageReq{
		Page: *commonmodel.NormalizePage(req.Page),
		Query: contractrepository.RelationGetReq{
			ActorID:           &req.ActorID,
			Type:              new(enum.RelationTypeFollow),
			ExcludedTargetIDs: req.ExcludedUserIDs,
		},
	})
	if err != nil {
		return nil, err
	}
	return &ListFollowingRelationsResp{
		Rows: pageResp.Rows,
		Page: &pageResp.Page,
	}, nil
}

type ListFollowersRelationsReq struct {
	Page            *commonmodel.PageReq
	TargetID        int64
	ExcludedUserIDs []int64
}

type ListFollowersRelationsResp struct {
	Rows []*model.Relation
	Page *commonmodel.PageResp
}

func (d *RelationUsecase) ListFollowers(ctx context.Context, req *ListFollowersRelationsReq) (*ListFollowersRelationsResp, error) {
	pageResp, err := d.relationRepo.Page(ctx, &contractrepository.RelationPageReq{
		Page: *commonmodel.NormalizePage(req.Page),
		Query: contractrepository.RelationGetReq{
			TargetID:         &req.TargetID,
			Type:             new(enum.RelationTypeFollow),
			ExcludedActorIDs: req.ExcludedUserIDs,
		},
	})
	if err != nil {
		return nil, err
	}
	return &ListFollowersRelationsResp{
		Rows: pageResp.Rows,
		Page: &pageResp.Page,
	}, nil
}

type ListBlockedRelationsReq struct {
	Page    *commonmodel.PageReq
	ActorID int64
}

type ListBlockedRelationsResp struct {
	Rows []*model.Relation
	Page *commonmodel.PageResp
}

func (d *RelationUsecase) ListBlocked(ctx context.Context, req *ListBlockedRelationsReq) (*ListBlockedRelationsResp, error) {
	pageResp, err := d.relationRepo.Page(ctx, &contractrepository.RelationPageReq{
		Page: *commonmodel.NormalizePage(req.Page),
		Query: contractrepository.RelationGetReq{
			ActorID: &req.ActorID,
			Type:    new(enum.RelationTypeBlock),
		},
	})
	if err != nil {
		return nil, err
	}
	return &ListBlockedRelationsResp{
		Rows: pageResp.Rows,
		Page: &pageResp.Page,
	}, nil
}

type MapRelationStatusReq struct {
	ActorID   int64
	TargetIDs []int64
}

func (d *RelationUsecase) MapStatus(ctx context.Context, req *MapRelationStatusReq) (map[int64]*model.RelationStatus, error) {
	statuses := make(map[int64]*model.RelationStatus, len(req.TargetIDs))
	for _, targetID := range req.TargetIDs {
		statuses[targetID] = &model.RelationStatus{
			TargetID: targetID,
		}
	}
	if req.ActorID <= 0 || len(req.TargetIDs) == 0 {
		return statuses, nil
	}
	listResp, err := d.relationRepo.List(ctx, &contractrepository.RelationGetReq{ActorID: &req.ActorID, TargetIDs: req.TargetIDs})
	if err != nil {
		return nil, err
	}
	for _, row := range listResp {
		if status, ok := statuses[row.TargetID]; ok {
			switch row.Type {
			case enum.RelationTypeFollow:
				status.Following = true
			case enum.RelationTypeBlock:
				status.Blocking = true
			}
		}
	}
	listResp, err = d.relationRepo.List(ctx, &contractrepository.RelationGetReq{TargetID: &req.ActorID, ActorIDs: req.TargetIDs})
	if err != nil {
		return nil, err
	}
	for _, row := range listResp {
		if status, ok := statuses[row.ActorID]; ok {
			switch row.Type {
			case enum.RelationTypeFollow:
				status.FollowedBy = true
			case enum.RelationTypeBlock:
				status.BlockedBy = true
			}
		}
	}
	return statuses, nil
}

func (d *RelationUsecase) ListBlockedCounterparts(ctx context.Context, userID int64) ([]int64, error) {
	if userID <= 0 {
		return []int64{}, nil
	}
	block := enum.RelationTypeBlock
	rows, err := d.relationRepo.List(ctx, &contractrepository.RelationGetReq{ActorOrTargetID: &userID, Type: &block})
	if err != nil {
		return nil, err
	}
	result := make([]int64, 0, len(rows))
	seen := make(map[int64]struct{}, len(rows))
	for _, row := range rows {
		if row == nil {
			continue
		}
		counterpart := row.TargetID
		if row.TargetID == userID {
			counterpart = row.ActorID
		}
		if counterpart > 0 {
			if _, ok := seen[counterpart]; !ok {
				seen[counterpart] = struct{}{}
				result = append(result, counterpart)
			}
		}
	}
	return result, nil
}
