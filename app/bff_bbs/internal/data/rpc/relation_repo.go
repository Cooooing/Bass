package rpc

import (
	"common/pkg/client/rpc"
	commonmodel "common/pkg/model"
	userv1enum "common/proto/gen/user/enum/v1"
	userv1 "common/proto/gen/user/v1"
	"context"

	contractrpc "bff_bbs/internal/biz/contract/rpc"

	"bff_bbs/internal/biz/model"

	"bff_bbs/internal/enum"
)

var _ contractrpc.RelationClient = (*RelationClient)(nil)

type RelationClient struct {
	userClient *rpc.UserClient
}

func NewRelationClient(
	userClient *rpc.UserClient,
) contractrpc.RelationClient {
	return &RelationClient{
		userClient: userClient,
	}
}

func (r *RelationClient) Follow(ctx context.Context, req *contractrpc.FollowRelationReq) error {
	_, err := r.userClient.Relation.FollowRelation(ctx, &userv1.FollowRelation_Req{
		ActorId:  req.ActorID,
		TargetId: req.TargetID,
	})
	if err != nil {
		return err
	}
	return nil
}

func (r *RelationClient) Unfollow(ctx context.Context, req *contractrpc.UnfollowRelationReq) error {
	_, err := r.userClient.Relation.UnfollowRelation(ctx, &userv1.UnfollowRelation_Req{
		ActorId:  req.ActorID,
		TargetId: req.TargetID,
	})
	if err != nil {
		return err
	}
	return nil
}

func (r *RelationClient) Block(ctx context.Context, req *contractrpc.BlockRelationReq) error {
	_, err := r.userClient.Relation.BlockRelation(ctx, &userv1.BlockRelation_Req{
		ActorId:  req.ActorID,
		TargetId: req.TargetID,
	})
	if err != nil {
		return err
	}
	return nil
}

func (r *RelationClient) Unblock(ctx context.Context, req *contractrpc.UnblockRelationReq) error {
	_, err := r.userClient.Relation.UnblockRelation(ctx, &userv1.UnblockRelation_Req{
		ActorId:  req.ActorID,
		TargetId: req.TargetID,
	})
	if err != nil {
		return err
	}
	return nil
}

func (r *RelationClient) ListFollowing(ctx context.Context, req *contractrpc.ListFollowingRelationsReq) (*contractrpc.ListFollowingRelationsResp, error) {
	reply, err := r.userClient.Relation.ListFollowingRelations(ctx, &userv1.ListFollowingRelations_Req{Page: req.Page.ToProto(), UserId: req.ActorID, ExcludedUserIds: req.ExcludedUserIDs})
	if err != nil {
		return nil, err
	}
	var page *commonmodel.PageResp
	if reply.GetPage() != nil {
		page = commonmodel.PageRespFromProto(reply.GetPage())
	}
	rows := make([]*model.Relation, 0, len(reply.GetRows()))
	for _, item := range reply.GetRows() {
		if item == nil {
			rows = append(rows, nil)
			continue
		}
		rows = append(rows, &model.Relation{ID: item.GetId(), Type: r.relationTypeFromUser(item.GetType()), ActorID: item.GetActorId(), TargetID: item.GetTargetId(), CreatedAt: new(item.GetCreatedAt().AsTime()), UpdatedAt: new(item.GetUpdatedAt().AsTime())})
	}
	return &contractrpc.ListFollowingRelationsResp{
		Page: page,
		Rows: rows,
	}, nil
}

func (r *RelationClient) ListFollowers(ctx context.Context, req *contractrpc.ListFollowersRelationsReq) (*contractrpc.ListFollowersRelationsResp, error) {
	reply, err := r.userClient.Relation.ListFollowersRelations(ctx, &userv1.ListFollowersRelations_Req{Page: req.Page.ToProto(), UserId: req.ActorID, ExcludedUserIds: req.ExcludedUserIDs})
	if err != nil {
		return nil, err
	}
	var page *commonmodel.PageResp
	if reply.GetPage() != nil {
		page = commonmodel.PageRespFromProto(reply.GetPage())
	}
	rows := make([]*model.Relation, 0, len(reply.GetRows()))
	for _, item := range reply.GetRows() {
		if item == nil {
			rows = append(rows, nil)
			continue
		}
		rows = append(rows, &model.Relation{ID: item.GetId(), Type: r.relationTypeFromUser(item.GetType()), ActorID: item.GetActorId(), TargetID: item.GetTargetId(), CreatedAt: new(item.GetCreatedAt().AsTime()), UpdatedAt: new(item.GetUpdatedAt().AsTime())})
	}
	return &contractrpc.ListFollowersRelationsResp{
		Page: page,
		Rows: rows,
	}, nil
}

func (r *RelationClient) ListBlocked(ctx context.Context, req *contractrpc.ListBlockedRelationsReq) (*contractrpc.ListBlockedRelationsResp, error) {
	var pageReq *commonmodel.PageReq
	if req.Page != nil {
		pageReq = &commonmodel.PageReq{
			Page: req.Page.Page,
			Size: req.Page.Size,
		}
	}
	reply, err := r.userClient.Relation.ListBlockedRelations(ctx, &userv1.ListBlockedRelations_Req{
		Page:   pageReq.ToProto(),
		UserId: req.ActorID,
	})
	if err != nil {
		return nil, err
	}
	var page *commonmodel.PageResp
	if reply.GetPage() != nil {
		page = commonmodel.PageRespFromProto(reply.GetPage())
	}
	rows := make([]*model.Relation, 0, len(reply.GetRows()))
	for _, item := range reply.GetRows() {
		if item == nil {
			rows = append(rows, nil)
			continue
		}
		rows = append(rows, &model.Relation{
			ID:        item.GetId(),
			Type:      r.relationTypeFromUser(item.GetType()),
			ActorID:   item.GetActorId(),
			TargetID:  item.GetTargetId(),
			CreatedAt: new(item.GetCreatedAt().AsTime()),
			UpdatedAt: new(item.GetUpdatedAt().AsTime()),
		})
	}
	return &contractrpc.ListBlockedRelationsResp{
		Page: page,
		Rows: rows,
	}, nil
}

func (r *RelationClient) GetStatus(ctx context.Context, req *contractrpc.GetStatusRelationReq) (*contractrpc.RelationStatus, error) {
	reply, err := r.userClient.Relation.MapRelationStatuses(ctx, &userv1.MapRelationStatuses_Req{
		ActorId:   req.ActorID,
		TargetIds: []int64{req.TargetID},
	})
	if err != nil {
		return nil, err
	}
	var out *contractrpc.RelationStatus
	if status := reply.GetStatuses()[req.TargetID]; status != nil {
		out = &contractrpc.RelationStatus{
			TargetID:   status.GetTargetId(),
			Following:  status.GetFollowing(),
			FollowedBy: status.GetFollowedBy(),
			Blocking:   status.GetBlocking(),
			BlockedBy:  status.GetBlockedBy(),
		}
	}
	return out, nil
}

func (r *RelationClient) MapStatus(ctx context.Context, actorID int64, targetIDs []int64) (map[int64]*contractrpc.RelationStatus, error) {
	if actorID == 0 || len(targetIDs) == 0 {
		return map[int64]*contractrpc.RelationStatus{}, nil
	}
	reply, err := r.userClient.Relation.MapRelationStatuses(ctx, &userv1.MapRelationStatuses_Req{ActorId: actorID, TargetIds: targetIDs})
	if err != nil {
		return nil, err
	}
	result := make(map[int64]*contractrpc.RelationStatus, len(reply.GetStatuses()))
	for targetID, status := range reply.GetStatuses() {
		result[targetID] = &contractrpc.RelationStatus{TargetID: targetID, Following: status.GetFollowing(), FollowedBy: status.GetFollowedBy(), Blocking: status.GetBlocking(), BlockedBy: status.GetBlockedBy()}
	}
	return result, nil
}

func (r *RelationClient) ListBlockedCounterparts(ctx context.Context, userID int64) ([]int64, error) {
	if userID <= 0 {
		return []int64{}, nil
	}
	reply, err := r.userClient.Relation.ListBlockedCounterparts(ctx, &userv1.ListBlockedCounterparts_Req{UserId: userID})
	if err != nil {
		return nil, err
	}
	return reply.GetUserIds(), nil
}

func (r *RelationClient) relationTypeFromUser(value userv1enum.RelationType) enum.RelationType {
	switch value {
	case userv1enum.RelationType_RELATION_TYPE_BLOCK:
		return enum.RelationTypeBlock
	default:
		return enum.RelationTypeFollow
	}
}
