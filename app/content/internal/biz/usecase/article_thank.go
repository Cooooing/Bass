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

	"content/internal/biz/model"
	"content/internal/config"
	"content/internal/enum"

	"github.com/dtm-labs/client/dtmgrpc"
)

// ArticleThankUsecase 编排文章感谢的积分转账。
type ArticleThankUsecase struct {
	articles contractrepository.ArticleRepo
	actions  contractrepository.ArticleActionRecordRepo
	outbox   contractrepository.OutboxEventRepo
	access   *ArticleAccessUsecase
	dtm      *commonclient.DTMClient
	branches *commonclient.TCCBranchCaller
	business *config.Business
}

func NewArticleThankUsecase(articles contractrepository.ArticleRepo, actions contractrepository.ArticleActionRecordRepo, outbox contractrepository.OutboxEventRepo, access *ArticleAccessUsecase, dtm *commonclient.DTMClient, branches *commonclient.TCCBranchCaller, business *config.Business) *ArticleThankUsecase {
	return &ArticleThankUsecase{articles: articles, actions: actions, outbox: outbox, access: access, dtm: dtm, branches: branches, business: business}
}
func (u *ArticleThankUsecase) Thank(ctx context.Context, access *model.ContentAccess, articleID int64) (bool, error) {
	article, err := u.articles.Get(ctx, &contractrepository.ArticleGetReq{Filter: &model.ArticleFilter{ArticleID: &articleID}})
	if err != nil {
		return false, err
	}
	if err = u.access.CanInteract(ctx, access, article); err != nil {
		return false, err
	}
	if article.CreatedBy == nil {
		return false, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_CONFLICT)
	}
	actor := access.ActorUserID
	action := enum.ArticleActionThank
	status := enum.ContentActionStatusPublished
	exists, err := u.actions.Exist(ctx, &contractrepository.ArticleActionRecordReq{ArticleID: &articleID, UserID: &actor, Type: &action, Status: &status})
	if err != nil || exists {
		return exists, err
	}
	points := int64(20)
	if u.business != nil && u.business.GetArticle().GetThankPoints() > 0 {
		points = u.business.GetArticle().GetThankPoints()
	}
	req := &contentv1.TCCArticleThank_Req{ArticleId: articleID, SenderUserId: actor, ReceiverUserId: *article.CreatedBy, Points: points}
	transfer := &economyv1.TCCPointsTransfer_Req{FromUserId: actor, ToUserId: *article.CreatedBy, Amount: points, OutRecordType: economyv1enum.EconomyRecordType_ECONOMY_RECORD_TYPE_ARTICLE_THANK_EXPENSE, InRecordType: economyv1enum.EconomyRecordType_ECONOMY_RECORD_TYPE_ARTICLE_THANK_REWARD, IdempotencyKey: new(fmt.Sprintf("article thank:%d", articleID))}
	_, err = u.dtm.InTCC(ctx, func(tcc *dtmgrpc.TccGrpc) error {
		if err = u.branches.Call(ctx, tcc, constant.ContentServiceName.String(), req, contentv1.TCCArticleThankService_Try_FullMethodName, contentv1.TCCArticleThankService_Confirm_FullMethodName, contentv1.TCCArticleThankService_Cancel_FullMethodName, &contentv1.TCCArticleThank_Resp{}); err != nil {
			return err
		}
		return u.branches.Call(ctx, tcc, constant.EconomyServiceName.String(), transfer, economyv1.TCCPointsTransferService_Try_FullMethodName, economyv1.TCCPointsTransferService_Confirm_FullMethodName, economyv1.TCCPointsTransferService_Cancel_FullMethodName, &economyv1.TCCPointsTransfer_Resp{})
	})
	return err == nil, err
}
