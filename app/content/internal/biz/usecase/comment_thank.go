package usecase

import (
	"context"
	"fmt"

	contractrepository "content/internal/biz/contract/repository"

	"common/pkg/apperror"
	commonclient "common/pkg/client"
	"common/pkg/constant"
	cerrors "common/proto/gen/common/errors/v1"
	contentv1 "common/proto/gen/content/v1"
	economyv1enum "common/proto/gen/economy/enum/v1"
	economyv1 "common/proto/gen/economy/v1"

	"github.com/dtm-labs/client/dtmgrpc"

	"content/internal/biz/model"
	"content/internal/config"
	"content/internal/enum"
)

type CommentThankUsecase struct {
	comments contractrepository.CommentRepo
	articles contractrepository.ArticleRepo
	actions  contractrepository.CommentActionRecordRepo
	access   *CommentAccessUsecase
	dtm      *commonclient.DTMClient
	branches *commonclient.TCCBranchCaller
	business *config.Business
}

func NewCommentThankUsecase(comments contractrepository.CommentRepo, articles contractrepository.ArticleRepo, actions contractrepository.CommentActionRecordRepo, access *CommentAccessUsecase, dtm *commonclient.DTMClient, branches *commonclient.TCCBranchCaller, business *config.Business) *CommentThankUsecase {
	return &CommentThankUsecase{comments: comments, articles: articles, actions: actions, access: access, dtm: dtm, branches: branches, business: business}
}
func (u *CommentThankUsecase) Thank(ctx context.Context, access *model.ContentAccess, commentID int64) (bool, error) {
	c, err := u.comments.Get(ctx, &contractrepository.CommentGetReq{Filter: &model.CommentFilter{CommentID: &commentID}})
	if err != nil {
		return false, err
	}
	a, err := u.articles.Get(ctx, &contractrepository.ArticleGetReq{Filter: &model.ArticleFilter{ArticleID: &c.ArticleID}})
	if err != nil {
		return false, err
	}
	if err = u.access.CanInteract(ctx, access, c, a); err != nil {
		return false, err
	}
	if c.CreatedBy == nil || *c.CreatedBy == access.ActorUserID {
		return false, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_FORBIDDEN)
	}
	actor := access.ActorUserID
	action := enum.CommentActionThank
	status := enum.ContentActionStatusPublished
	exists, err := u.actions.Exist(ctx, &contractrepository.CommentActionRecordReq{CommentID: &commentID, UserID: &actor, Type: &action, Status: &status})
	if err != nil || exists {
		return exists, err
	}
	points := int64(20)
	if u.business != nil && u.business.GetComment().GetThankPoints() > 0 {
		points = u.business.GetComment().GetThankPoints()
	}
	req := &contentv1.TCCCommentThank_Req{CommentId: commentID, SenderUserId: actor, ReceiverUserId: *c.CreatedBy, Points: points}
	transfer := &economyv1.TCCPointsTransfer_Req{FromUserId: actor, ToUserId: *c.CreatedBy, Amount: points, OutRecordType: economyv1enum.EconomyRecordType_ECONOMY_RECORD_TYPE_COMMENT_THANK_EXPENSE, InRecordType: economyv1enum.EconomyRecordType_ECONOMY_RECORD_TYPE_COMMENT_THANK_REWARD, IdempotencyKey: new(fmt.Sprintf("comment thank:%d", commentID))}
	_, err = u.dtm.InTCC(ctx, func(t *dtmgrpc.TccGrpc) error {
		if err = u.branches.Call(ctx, t, constant.ContentServiceName.String(), req, contentv1.TCCCommentThankService_Try_FullMethodName, contentv1.TCCCommentThankService_Confirm_FullMethodName, contentv1.TCCCommentThankService_Cancel_FullMethodName, &contentv1.TCCCommentThank_Resp{}); err != nil {
			return err
		}
		return u.branches.Call(ctx, t, constant.EconomyServiceName.String(), transfer, economyv1.TCCPointsTransferService_Try_FullMethodName, economyv1.TCCPointsTransferService_Confirm_FullMethodName, economyv1.TCCPointsTransferService_Cancel_FullMethodName, &economyv1.TCCPointsTransfer_Resp{})
	})
	return err == nil, err
}
