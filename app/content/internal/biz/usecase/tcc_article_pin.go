package usecase

import (
	"context"

	"common/pkg/apperror"
	commonclient "common/pkg/client"
	cerrors "common/proto/gen/common/errors/v1"
	contentv1 "common/proto/gen/content/v1"
)

// TCCArticlePinUsecase runs the content branch of a personal paid pin.
type TCCArticlePinUsecase struct {
	pins   *ArticlePinUsecase
	branch commonclient.TCCBranchExecutor
}

func NewTCCArticlePinUsecase(pins *ArticlePinUsecase, branch commonclient.TCCBranchExecutor) *TCCArticlePinUsecase {
	return &TCCArticlePinUsecase{pins: pins, branch: branch}
}

func (u *TCCArticlePinUsecase) Try(ctx context.Context, req *contentv1.TCCArticlePin_Req) error {
	return u.branch.Execute(ctx, func(ctx context.Context) error {
		if err := validArticlePinTCC(req); err != nil {
			return err
		}
		return u.pins.TryAuthor(ctx, &ArticlePinReq{ArticleID: req.GetArticleId(), OperatorUserID: req.GetUserId(), Rank: req.GetRank()}, req.GetPoints(), req.GetDuration().AsDuration())
	})
}

func (u *TCCArticlePinUsecase) Confirm(ctx context.Context, req *contentv1.TCCArticlePin_Req) error {
	return u.branch.Execute(ctx, func(ctx context.Context) error {
		if err := validArticlePinTCC(req); err != nil {
			return err
		}
		return u.pins.ConfirmAuthor(ctx, &ArticlePinReq{ArticleID: req.GetArticleId(), OperatorUserID: req.GetUserId(), Rank: req.GetRank()}, req.GetPoints(), req.GetDuration().AsDuration())
	})
}

func (u *TCCArticlePinUsecase) Cancel(ctx context.Context, req *contentv1.TCCArticlePin_Req) error {
	return u.branch.Execute(ctx, func(context.Context) error {
		if err := validArticlePinTCC(req); err != nil {
			return err
		}
		return nil
	})
}

func validArticlePinTCC(req *contentv1.TCCArticlePin_Req) error {
	if req == nil || req.GetArticleId() <= 0 || req.GetUserId() <= 0 || req.GetPoints() <= 0 || req.GetDuration() == nil || req.GetDuration().AsDuration() <= 0 {
		return apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	return nil
}
