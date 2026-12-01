package usecase

import (
	"common/pkg/apperror"
	commonmodel "common/pkg/model"
	cerrors "common/proto/gen/common/errors/v1"
	"context"

	contractrpc "bff_bbs/internal/biz/contract/rpc"

	"bff_bbs/internal/biz/model"
)

type RelationUsecase struct {
	relationClient contractrpc.RelationClient
}

func NewRelationUsecase(
	relationClient contractrpc.RelationClient,
) *RelationUsecase {
	return &RelationUsecase{
		relationClient: relationClient,
	}
}

type FollowReq struct {
	ActorID  int64
	TargetID int64
}

func (u *RelationUsecase) Follow(ctx context.Context, req *FollowReq) error {
	if req == nil {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RELATION_INVALID)
	}
	if req.ActorID == req.TargetID {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_SELF_OPERATION_NOT_ALLOWED)
	}
	return u.relationClient.Follow(ctx, &contractrpc.FollowRelationReq{
		ActorID:  req.ActorID,
		TargetID: req.TargetID,
	})
}

type UnfollowReq struct {
	ActorID  int64
	TargetID int64
}

func (u *RelationUsecase) Unfollow(ctx context.Context, req *UnfollowReq) error {
	if req == nil {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RELATION_INVALID)
	}
	if req.ActorID == req.TargetID {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_SELF_OPERATION_NOT_ALLOWED)
	}
	return u.relationClient.Unfollow(ctx, &contractrpc.UnfollowRelationReq{
		ActorID:  req.ActorID,
		TargetID: req.TargetID,
	})
}

type BlockReq struct {
	ActorID  int64
	TargetID int64
}

func (u *RelationUsecase) Block(ctx context.Context, req *BlockReq) error {
	if req == nil {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RELATION_INVALID)
	}
	if req.ActorID == req.TargetID {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_SELF_OPERATION_NOT_ALLOWED)
	}
	return u.relationClient.Block(ctx, &contractrpc.BlockRelationReq{
		ActorID:  req.ActorID,
		TargetID: req.TargetID,
	})
}

type UnblockReq struct {
	ActorID  int64
	TargetID int64
}

func (u *RelationUsecase) Unblock(ctx context.Context, req *UnblockReq) error {
	if req == nil {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RELATION_INVALID)
	}
	if req.ActorID == req.TargetID {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_SELF_OPERATION_NOT_ALLOWED)
	}
	return u.relationClient.Unblock(ctx, &contractrpc.UnblockRelationReq{
		ActorID:  req.ActorID,
		TargetID: req.TargetID,
	})
}

type ListFollowingReq struct {
	ActorID int64
	Page    *commonmodel.PageReq
}

type RelationListResp struct {
	Page *commonmodel.PageResp
	Rows []*model.Relation
}

func (u *RelationUsecase) ListFollowing(ctx context.Context, req *ListFollowingReq) (*RelationListResp, error) {
	if req == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RELATION_INVALID)
	}
	var page *commonmodel.PageReq
	if req.Page != nil {
		page = &commonmodel.PageReq{
			Page: req.Page.Page,
			Size: req.Page.Size,
		}
	}
	excludedUserIDs, err := u.relationClient.ListBlockedCounterparts(ctx, req.ActorID)
	if err != nil {
		return nil, err
	}
	resp, err := u.relationClient.ListFollowing(ctx, &contractrpc.ListFollowingRelationsReq{
		ActorID:         req.ActorID,
		Page:            page,
		ExcludedUserIDs: excludedUserIDs,
	})
	if err != nil {
		return nil, err
	}
	return &RelationListResp{
		Page: resp.Page,
		Rows: resp.Rows,
	}, nil
}

type ListFollowersReq struct {
	ActorID int64
	Page    *commonmodel.PageReq
}

func (u *RelationUsecase) ListFollowers(ctx context.Context, req *ListFollowersReq) (*RelationListResp, error) {
	if req == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RELATION_INVALID)
	}
	var page *commonmodel.PageReq
	if req.Page != nil {
		page = &commonmodel.PageReq{
			Page: req.Page.Page,
			Size: req.Page.Size,
		}
	}
	excludedUserIDs, err := u.relationClient.ListBlockedCounterparts(ctx, req.ActorID)
	if err != nil {
		return nil, err
	}
	resp, err := u.relationClient.ListFollowers(ctx, &contractrpc.ListFollowersRelationsReq{
		ActorID:         req.ActorID,
		Page:            page,
		ExcludedUserIDs: excludedUserIDs,
	})
	if err != nil {
		return nil, err
	}
	return &RelationListResp{
		Page: resp.Page,
		Rows: resp.Rows,
	}, nil
}

type ListBlockedReq struct {
	ActorID int64
	Page    *commonmodel.PageReq
}

func (u *RelationUsecase) ListBlocked(ctx context.Context, req *ListBlockedReq) (*RelationListResp, error) {
	if req == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RELATION_INVALID)
	}
	var page *commonmodel.PageReq
	if req.Page != nil {
		page = &commonmodel.PageReq{
			Page: req.Page.Page,
			Size: req.Page.Size,
		}
	}
	resp, err := u.relationClient.ListBlocked(ctx, &contractrpc.ListBlockedRelationsReq{
		ActorID: req.ActorID,
		Page:    page,
	})
	if err != nil {
		return nil, err
	}
	return &RelationListResp{
		Page: resp.Page,
		Rows: resp.Rows,
	}, nil
}

type GetStatusReq struct {
	ActorID  int64
	TargetID int64
}

func (u *RelationUsecase) GetStatus(ctx context.Context, req *GetStatusReq) (*contractrpc.RelationStatus, error) {
	if req == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_RELATION_INVALID)
	}
	resp, err := u.relationClient.GetStatus(ctx, &contractrpc.GetStatusRelationReq{
		ActorID:  req.ActorID,
		TargetID: req.TargetID,
	})
	if err != nil {
		return nil, err
	}
	return resp, nil
}
