package service

import (
	"common/pkg/apperror"
	"common/pkg/constant"
	commonmodel "common/pkg/model"
	"common/pkg/server"
	"common/pkg/util"
	bbscontentv1enum "common/proto/gen/bff_bbs/content/enum/v1"
	bbscontentv1 "common/proto/gen/bff_bbs/content/v1"
	bbsuserv1enum "common/proto/gen/bff_bbs/user/enum/v1"
	cerrors "common/proto/gen/common/errors/v1"
	"common/proto/gen/common/v1"
	"context"
	"time"

	"bff_bbs/internal/biz/model"
	"bff_bbs/internal/biz/usecase"

	"github.com/go-kratos/kratos/v3/transport/grpc"
	"github.com/go-kratos/kratos/v3/transport/http"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type ContentArticleService struct {
	bbscontentv1.UnimplementedArticleServiceServer
	contentArticleUsecase *usecase.ContentArticleUsecase
}

func NewContentArticleService(
	contentArticleUsecase *usecase.ContentArticleUsecase,
) *ContentArticleService {
	return &ContentArticleService{contentArticleUsecase: contentArticleUsecase}
}

func (s *ContentArticleService) RegisterGrpc(gs *grpc.Server) {}

func (s *ContentArticleService) RegisterHTTP(hs *http.Server) {
	bbscontentv1.RegisterArticleServiceHTTPServer(hs, s)
}

func (s *ContentArticleService) CreateDraftArticle(ctx context.Context, req *bbscontentv1.CreateDraftArticle_Req) (*bbscontentv1.CreateDraftArticle_Resp, error) {
	user, ok := util.GetContextValue[*commonmodel.User](ctx, constant.CtxUserInfo)
	if !ok || user == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_TOKEN_REQUIRED)
	}
	article := req.GetArticle()
	if article == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_CONTENT_ARTICLE_INVALID)
	}
	var poll *model.ArticlePollDraft
	if article.GetPoll() != nil && article.GetPoll().GetEndsAt() != nil {
		poll = &model.ArticlePollDraft{Options: article.GetPoll().GetOptions(), EndsAt: article.GetPoll().GetEndsAt().AsTime(), MaxChoices: article.GetPoll().GetMaxChoices()}
	}
	articleID, err := s.contentArticleUsecase.CreateDraftArticle(ctx, &usecase.CreateDraftArticleReq{UserID: user.ID, Article: &usecase.ContentArticleSave{Title: article.GetTitle(), Content: article.GetContent(), RewardContent: article.RewardContent, RewardPoints: article.RewardPoints, Type: int32(article.GetType()), Statement: article.Statement, Commentable: article.Commentable, Poll: poll, Lottery: s.articleLotteryDraft(article.GetLottery())}})
	if err != nil {
		return nil, err
	}
	return &bbscontentv1.CreateDraftArticle_Resp{ArticleId: articleID}, nil
}

func (s *ContentArticleService) UpdateDraftArticle(ctx context.Context, req *bbscontentv1.UpdateDraftArticle_Req) (*bbscontentv1.UpdateDraftArticle_Resp, error) {
	user, ok := util.GetContextValue[*commonmodel.User](ctx, constant.CtxUserInfo)
	if !ok || user == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_TOKEN_REQUIRED)
	}
	article := req.GetArticle()
	if article == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_CONTENT_ARTICLE_INVALID)
	}
	var poll *model.ArticlePollDraft
	if article.GetPoll() != nil && article.GetPoll().GetEndsAt() != nil {
		poll = &model.ArticlePollDraft{Options: article.GetPoll().GetOptions(), EndsAt: article.GetPoll().GetEndsAt().AsTime(), MaxChoices: article.GetPoll().GetMaxChoices()}
	}
	articleID, err := s.contentArticleUsecase.UpdateDraftArticle(ctx, &usecase.UpdateDraftArticleReq{UserID: user.ID, ArticleID: req.GetArticleId(), Article: &usecase.ContentArticleSave{Title: article.GetTitle(), Content: article.GetContent(), RewardContent: article.RewardContent, RewardPoints: article.RewardPoints, Type: int32(article.GetType()), Statement: article.Statement, Commentable: article.Commentable, Poll: poll, Lottery: s.articleLotteryDraft(article.GetLottery())}})
	if err != nil {
		return nil, err
	}
	return &bbscontentv1.UpdateDraftArticle_Resp{ArticleId: articleID}, nil
}

func (s *ContentArticleService) PublishArticle(ctx context.Context, req *bbscontentv1.PublishArticle_Req) (*bbscontentv1.PublishArticle_Resp, error) {
	user, ok := util.GetContextValue[*commonmodel.User](ctx, constant.CtxUserInfo)
	if !ok || user == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_TOKEN_REQUIRED)
	}
	var scheduledAt *time.Time
	if req.GetScheduledAt() != nil {
		value := req.GetScheduledAt().AsTime()
		if !value.After(time.Now().Add(5*time.Minute)) || value.After(time.Now().AddDate(0, 3, 0)) {
			return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_CONTENT_ARTICLE_SCHEDULED_AT_OUT_OF_RANGE)
		}
		scheduledAt = &value
	}
	err := s.contentArticleUsecase.PublishArticle(ctx, &usecase.PublishArticleReq{UserID: user.ID, ArticleID: req.GetArticleId(), ScheduledAt: scheduledAt, IP: server.ClientIP(ctx)})
	return &bbscontentv1.PublishArticle_Resp{}, err
}

func (s *ContentArticleService) CancelPublishArticle(ctx context.Context, req *bbscontentv1.CancelPublishArticle_Req) (*bbscontentv1.CancelPublishArticle_Resp, error) {
	user, ok := util.GetContextValue[*commonmodel.User](ctx, constant.CtxUserInfo)
	if !ok || user == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_TOKEN_REQUIRED)
	}
	err := s.contentArticleUsecase.CancelPublishArticle(ctx, &usecase.CancelPublishArticleReq{UserID: user.ID, ArticleID: req.GetArticleId()})
	return &bbscontentv1.CancelPublishArticle_Resp{}, err
}

func (s *ContentArticleService) DiscardDraftArticle(ctx context.Context, req *bbscontentv1.DiscardDraftArticle_Req) (*bbscontentv1.DiscardDraftArticle_Resp, error) {
	user, ok := util.GetContextValue[*commonmodel.User](ctx, constant.CtxUserInfo)
	if !ok || user == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_TOKEN_REQUIRED)
	}
	err := s.contentArticleUsecase.DiscardDraftArticle(ctx, &usecase.DiscardDraftArticleReq{UserID: user.ID, ArticleID: req.GetArticleId()})
	return &bbscontentv1.DiscardDraftArticle_Resp{}, err
}

func (s *ContentArticleService) ArchiveArticle(ctx context.Context, req *bbscontentv1.ArchiveArticle_Req) (*bbscontentv1.ArchiveArticle_Resp, error) {
	user, ok := util.GetContextValue[*commonmodel.User](ctx, constant.CtxUserInfo)
	if !ok || user == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_TOKEN_REQUIRED)
	}
	err := s.contentArticleUsecase.ArchiveArticle(ctx, &usecase.ArchiveArticleReq{UserID: user.ID, ArticleID: req.GetArticleId(), Reason: req.Reason})
	return &bbscontentv1.ArchiveArticle_Resp{}, err
}

func (s *ContentArticleService) SetPinnedArticleComment(ctx context.Context, req *bbscontentv1.SetPinnedArticleComment_Req) (*bbscontentv1.SetPinnedArticleComment_Resp, error) {
	user, ok := util.GetContextValue[*commonmodel.User](ctx, constant.CtxUserInfo)
	if !ok || user == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_TOKEN_REQUIRED)
	}
	err := s.contentArticleUsecase.SetPinnedArticleComment(ctx, &usecase.SetPinnedArticleCommentReq{UserID: user.ID, ArticleID: req.GetArticleId(), CommentID: req.CommentId})
	return &bbscontentv1.SetPinnedArticleComment_Resp{}, err
}

func (s *ContentArticleService) AcceptArticleAnswer(ctx context.Context, req *bbscontentv1.AcceptArticleAnswer_Req) (*bbscontentv1.AcceptArticleAnswer_Resp, error) {
	user, ok := util.GetContextValue[*commonmodel.User](ctx, constant.CtxUserInfo)
	if !ok || user == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_TOKEN_REQUIRED)
	}
	err := s.contentArticleUsecase.AcceptArticleAnswer(ctx, user.ID, req.GetArticleId(), req.GetCommentId())
	return &bbscontentv1.AcceptArticleAnswer_Resp{}, err
}

func (s *ContentArticleService) VoteArticlePoll(ctx context.Context, req *bbscontentv1.VoteArticlePoll_Req) (*bbscontentv1.VoteArticlePoll_Resp, error) {
	user, ok := util.GetContextValue[*commonmodel.User](ctx, constant.CtxUserInfo)
	if !ok || user == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_TOKEN_REQUIRED)
	}
	err := s.contentArticleUsecase.VoteArticlePoll(ctx, &usecase.VoteArticlePollReq{UserID: user.ID, ArticleID: req.GetArticleId(), OptionIDs: req.GetOptionIds()})
	return &bbscontentv1.VoteArticlePoll_Resp{}, err
}

func (s *ContentArticleService) EnterArticleLottery(ctx context.Context, req *bbscontentv1.EnterArticleLottery_Req) (*bbscontentv1.EnterArticleLottery_Resp, error) {
	user, ok := util.GetContextValue[*commonmodel.User](ctx, constant.CtxUserInfo)
	if !ok || user == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_TOKEN_REQUIRED)
	}
	err := s.contentArticleUsecase.EnterArticleLottery(ctx, &usecase.EnterArticleLotteryReq{UserID: user.ID, ArticleID: req.GetArticleId(), Entered: req.GetEntered()})
	return &bbscontentv1.EnterArticleLottery_Resp{}, err
}

func (s *ContentArticleService) ListArticles(ctx context.Context, req *bbscontentv1.ListArticles_Req) (*bbscontentv1.ListArticles_Resp, error) {
	var userID int64
	if user, ok := util.GetContextValue[*commonmodel.User](ctx, constant.CtxUserInfo); ok && user != nil {
		userID = user.ID
	}
	var query *usecase.ArticleQuery
	if req.GetQuery() != nil {
		q := req.GetQuery()
		query = &usecase.ArticleQuery{TagID: q.TagId, DomainID: q.DomainId, AuthorID: q.AuthorId}
		if q.Type != nil {
			query.Type = new(int32(q.GetType()))
		}
		if q.Order != nil {
			query.Order = new(int32(q.GetOrder()))
		}
		if q.PublishStatus != nil {
			query.PublishStatus = new(int32(q.GetPublishStatus()))
		}
		if q.Visibility != nil {
			query.Visibility = new(int32(q.GetVisibility()))
		}
	}
	resp, err := s.contentArticleUsecase.ListArticles(ctx, &usecase.ListArticlesReq{UserID: userID, Page: commonmodel.PageReqFromProto(req.GetPage()), Query: query})
	if err != nil {
		return nil, err
	}
	rows := make([]*bbscontentv1.ArticleListItem, 0, len(resp.Rows))
	for _, row := range resp.Rows {
		rows = append(rows, s.articleListItem(row))
	}
	var page *common.PageResp
	if resp.Page != nil {
		page = resp.Page.ToProto()
	}
	return &bbscontentv1.ListArticles_Resp{Page: page, Rows: rows}, nil
}

func (s *ContentArticleService) ListNearbyArticles(ctx context.Context, req *bbscontentv1.ListNearbyArticles_Req) (*bbscontentv1.ListNearbyArticles_Resp, error) {
	user, ok := util.GetContextValue[*commonmodel.User](ctx, constant.CtxUserInfo)
	if !ok || user == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_TOKEN_REQUIRED)
	}
	result, err := s.contentArticleUsecase.ListNearbyArticles(ctx, user.ID, commonmodel.PageReqFromProto(req.GetPage()))
	if err != nil {
		return nil, err
	}
	rows := make([]*bbscontentv1.ArticleListItem, 0, len(result.Rows))
	for _, row := range result.Rows {
		rows = append(rows, s.articleListItem(row))
	}
	var page *common.PageResp
	if result.Page != nil {
		page = result.Page.ToProto()
	}
	return &bbscontentv1.ListNearbyArticles_Resp{Page: page, Rows: rows}, nil
}

func (s *ContentArticleService) ListFollowingArticles(ctx context.Context, req *bbscontentv1.ListFollowingArticles_Req) (*bbscontentv1.ListFollowingArticles_Resp, error) {
	user, ok := util.GetContextValue[*commonmodel.User](ctx, constant.CtxUserInfo)
	if !ok || user == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_TOKEN_REQUIRED)
	}
	result, err := s.contentArticleUsecase.ListFollowingArticles(ctx, user.ID, commonmodel.PageReqFromProto(req.GetPage()))
	if err != nil {
		return nil, err
	}
	rows := make([]*bbscontentv1.ArticleListItem, 0, len(result.Rows))
	for _, row := range result.Rows {
		rows = append(rows, s.articleListItem(row))
	}
	var page *common.PageResp
	if result.Page != nil {
		page = result.Page.ToProto()
	}
	return &bbscontentv1.ListFollowingArticles_Resp{Page: page, Rows: rows}, nil
}

func (s *ContentArticleService) PageCollectedArticles(ctx context.Context, req *bbscontentv1.PageCollectedArticles_Req) (*bbscontentv1.PageCollectedArticles_Resp, error) {
	user, ok := util.GetContextValue[*commonmodel.User](ctx, constant.CtxUserInfo)
	if !ok || user == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_TOKEN_REQUIRED)
	}
	result, err := s.contentArticleUsecase.PageCollectedArticles(ctx, user.ID, commonmodel.PageReqFromProto(req.GetPage()))
	if err != nil {
		return nil, err
	}
	rows := make([]*bbscontentv1.ArticleListItem, 0, len(result.Rows))
	for _, row := range result.Rows {
		rows = append(rows, s.articleListItem(row))
	}
	var page *common.PageResp
	if result.Page != nil {
		page = result.Page.ToProto()
	}
	return &bbscontentv1.PageCollectedArticles_Resp{Rows: rows, Page: page}, nil
}

func (s *ContentArticleService) PageWatchedArticles(ctx context.Context, req *bbscontentv1.PageWatchedArticles_Req) (*bbscontentv1.PageWatchedArticles_Resp, error) {
	user, ok := util.GetContextValue[*commonmodel.User](ctx, constant.CtxUserInfo)
	if !ok || user == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_TOKEN_REQUIRED)
	}
	result, err := s.contentArticleUsecase.PageWatchedArticles(ctx, user.ID, commonmodel.PageReqFromProto(req.GetPage()))
	if err != nil {
		return nil, err
	}
	rows := make([]*bbscontentv1.ArticleListItem, 0, len(result.Rows))
	for _, row := range result.Rows {
		rows = append(rows, s.articleListItem(row))
	}
	var page *common.PageResp
	if result.Page != nil {
		page = result.Page.ToProto()
	}
	return &bbscontentv1.PageWatchedArticles_Resp{Rows: rows, Page: page}, nil
}

func (s *ContentArticleService) GetArticle(ctx context.Context, req *bbscontentv1.GetArticle_Req) (*bbscontentv1.GetArticle_Resp, error) {
	var userID int64
	if user, ok := util.GetContextValue[*commonmodel.User](ctx, constant.CtxUserInfo); ok && user != nil {
		userID = user.ID
	}
	publishStatus := bbscontentv1enum.ArticlePublishStatus_ARTICLE_PUBLISH_STATUS_PUBLISHED
	if req.PublishStatus != nil {
		publishStatus = req.GetPublishStatus()
	}
	row, err := s.contentArticleUsecase.GetArticle(ctx, &usecase.GetArticleReq{UserID: userID, ArticleID: req.GetArticleId(), PublishStatus: new(int32(publishStatus))})
	if err != nil {
		return nil, err
	}
	if row.PublishStatus == int32(bbscontentv1enum.ArticlePublishStatus_ARTICLE_PUBLISH_STATUS_PUBLISHED) && row.Visibility == int32(bbscontentv1enum.ArticleVisibility_ARTICLE_VISIBILITY_PUBLIC) && row.Restriction == int32(bbscontentv1enum.ContentRestriction_CONTENT_RESTRICTION_NONE) {
		ip := server.ClientIP(ctx)
		userAgent := server.GetHeader(ctx, constant.HeaderUserAgent)
		_ = s.contentArticleUsecase.ViewArticle(ctx, &usecase.ViewArticleReq{UserID: userID, ArticleID: req.GetArticleId(), IP: &ip, UserAgent: &userAgent})
	}
	return &bbscontentv1.GetArticle_Resp{Article: s.articleDetail(row)}, nil
}

func (s *ContentArticleService) PageArticleViewHistory(
	ctx context.Context,
	req *bbscontentv1.PageArticleViewHistory_Req,
) (*bbscontentv1.PageArticleViewHistory_Resp, error) {
	user, ok := util.GetContextValue[*commonmodel.User](ctx, constant.CtxUserInfo)
	if !ok || user == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_TOKEN_REQUIRED)
	}
	result, err := s.contentArticleUsecase.PageViewHistory(ctx, user.ID, commonmodel.PageReqFromProto(req.GetPage()))
	if err != nil {
		return nil, err
	}
	rows := make([]*bbscontentv1.ArticleViewHistoryItem, 0, len(result.Rows))
	for _, row := range result.Rows {
		if row == nil || row.Article == nil {
			continue
		}
		item := &bbscontentv1.ArticleViewHistoryItem{Article: s.articleListItem(row.Article)}
		if row.ViewedAt != nil {
			item.ViewedAt = timestamppb.New(*row.ViewedAt)
		}
		rows = append(rows, item)
	}
	var page *common.PageResp
	if result.Page != nil {
		page = result.Page.ToProto()
	}
	return &bbscontentv1.PageArticleViewHistory_Resp{Rows: rows, Page: page}, nil
}

func (s *ContentArticleService) LikeArticle(ctx context.Context, req *bbscontentv1.LikeArticle_Req) (*bbscontentv1.LikeArticle_Resp, error) {
	user, ok := util.GetContextValue[*commonmodel.User](ctx, constant.CtxUserInfo)
	if !ok || user == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_TOKEN_REQUIRED)
	}
	v, err := s.contentArticleUsecase.LikeArticle(ctx, &usecase.LikeArticleReq{UserID: user.ID, ArticleID: req.GetArticleId(), Active: req.GetActive()})
	return &bbscontentv1.LikeArticle_Resp{Liked: v}, err
}
func (s *ContentArticleService) ThankArticle(ctx context.Context, req *bbscontentv1.ThankArticle_Req) (*bbscontentv1.ThankArticle_Resp, error) {
	user, ok := util.GetContextValue[*commonmodel.User](ctx, constant.CtxUserInfo)
	if !ok || user == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_TOKEN_REQUIRED)
	}
	v, err := s.contentArticleUsecase.ThankArticle(ctx, &usecase.ThankArticleReq{UserID: user.ID, ArticleID: req.GetArticleId()})
	return &bbscontentv1.ThankArticle_Resp{Thanked: v}, err
}
func (s *ContentArticleService) CollectArticle(ctx context.Context, req *bbscontentv1.CollectArticle_Req) (*bbscontentv1.CollectArticle_Resp, error) {
	user, ok := util.GetContextValue[*commonmodel.User](ctx, constant.CtxUserInfo)
	if !ok || user == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_TOKEN_REQUIRED)
	}
	v, err := s.contentArticleUsecase.CollectArticle(ctx, &usecase.CollectArticleReq{UserID: user.ID, ArticleID: req.GetArticleId(), Active: req.GetActive()})
	return &bbscontentv1.CollectArticle_Resp{Collected: v}, err
}

func (s *ContentArticleService) CountCollectedArticles(ctx context.Context, _ *bbscontentv1.CountCollectedArticles_Req) (*bbscontentv1.CountCollectedArticles_Resp, error) {
	user, ok := util.GetContextValue[*commonmodel.User](ctx, constant.CtxUserInfo)
	if !ok || user == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_TOKEN_REQUIRED)
	}
	count, err := s.contentArticleUsecase.CountCollectedArticles(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	return &bbscontentv1.CountCollectedArticles_Resp{Count: count}, nil
}

func (s *ContentArticleService) WatchArticle(ctx context.Context, req *bbscontentv1.WatchArticle_Req) (*bbscontentv1.WatchArticle_Resp, error) {
	user, ok := util.GetContextValue[*commonmodel.User](ctx, constant.CtxUserInfo)
	if !ok || user == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_TOKEN_REQUIRED)
	}
	v, err := s.contentArticleUsecase.WatchArticle(ctx, &usecase.WatchArticleReq{UserID: user.ID, ArticleID: req.GetArticleId(), Active: req.GetActive()})
	return &bbscontentv1.WatchArticle_Resp{Watched: v}, err
}
func (s *ContentArticleService) RewardArticle(ctx context.Context, req *bbscontentv1.RewardArticle_Req) (*bbscontentv1.RewardArticle_Resp, error) {
	user, ok := util.GetContextValue[*commonmodel.User](ctx, constant.CtxUserInfo)
	if !ok || user == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_TOKEN_REQUIRED)
	}
	rewarded, err := s.contentArticleUsecase.RewardArticle(ctx, &usecase.RewardArticleReq{UserID: user.ID, ArticleID: req.GetArticleId()})
	return &bbscontentv1.RewardArticle_Resp{Rewarded: rewarded}, err
}

func (s *ContentArticleService) CreateAuthorArticlePin(ctx context.Context, req *bbscontentv1.CreateAuthorArticlePin_Req) (*bbscontentv1.CreateAuthorArticlePin_Resp, error) {
	user, ok := util.GetContextValue[*commonmodel.User](ctx, constant.CtxUserInfo)
	if !ok || user == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_TOKEN_REQUIRED)
	}
	if req.GetDuration() == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_COMMON_INVALID_ARGUMENT)
	}
	result, err := s.contentArticleUsecase.CreateAuthorArticlePin(ctx, &usecase.AuthorArticlePinReq{UserID: user.ID, ArticleID: req.GetArticleId(), Duration: req.GetDuration().AsDuration()})
	if err != nil {
		return nil, err
	}
	return &bbscontentv1.CreateAuthorArticlePin_Resp{Pin: s.articlePin(result.Pin), PointsCost: result.PointsCost}, nil
}

func (s *ContentArticleService) CancelAuthorArticlePin(ctx context.Context, req *bbscontentv1.CancelAuthorArticlePin_Req) (*bbscontentv1.CancelAuthorArticlePin_Resp, error) {
	user, ok := util.GetContextValue[*commonmodel.User](ctx, constant.CtxUserInfo)
	if !ok || user == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_TOKEN_REQUIRED)
	}
	err := s.contentArticleUsecase.CancelAuthorArticlePin(ctx, &usecase.AuthorArticlePinReq{UserID: user.ID, ArticleID: req.GetArticleId()})
	return &bbscontentv1.CancelAuthorArticlePin_Resp{}, err
}

func (s *ContentArticleService) articleListItem(row *model.ArticleListItem) *bbscontentv1.ArticleListItem {
	if row == nil {
		return nil
	}
	tags := make([]*bbscontentv1.ArticleTag, 0, len(row.Tags))
	for _, item := range row.Tags {
		tags = append(tags, &bbscontentv1.ArticleTag{Id: item.ID, Code: item.Code, Name: item.Name, Icon: item.Icon, DomainId: item.DomainID})
	}
	domains := make([]*bbscontentv1.ArticleDomain, 0, len(row.Domains))
	for _, item := range row.Domains {
		domains = append(domains, &bbscontentv1.ArticleDomain{Id: item.ID, Code: item.Code, Name: item.Name, Icon: item.Icon, Url: item.URL})
	}
	var viewerActionState *bbscontentv1.ArticleViewerActionState
	if row.ViewerActionState != nil {
		viewerActionState = &bbscontentv1.ArticleViewerActionState{Liked: row.ViewerActionState.Liked, Thanked: row.ViewerActionState.Thanked, Collected: row.ViewerActionState.Collected, Rewarded: row.ViewerActionState.Rewarded, Watched: row.ViewerActionState.Watched}
	}
	out := &bbscontentv1.ArticleListItem{Id: row.ID, Title: row.Title, Content: row.Content, ContentRender: row.ContentRender, HasPostscript: row.HasPostscript, HasReward: row.HasReward, PublishStatus: bbscontentv1enum.ArticlePublishStatus(row.PublishStatus), Visibility: bbscontentv1enum.ArticleVisibility(row.Visibility), Restriction: bbscontentv1enum.ContentRestriction(row.Restriction), Type: bbscontentv1enum.ArticleType(row.Type), Statement: row.Statement, Commentable: row.Commentable, ViewCount: row.ViewCount, ThankCount: row.ThankCount, LikeCount: row.LikeCount, CollectCount: row.CollectCount, WatchCount: row.WatchCount, RewardCount: row.RewardCount, ReplyCount: row.ReplyCount, CoverImageUrl: row.CoverImageURL, ViewerActionState: viewerActionState, LastReplyUser: s.accountProfile(row.LastReplyUser), AuthorUser: s.accountProfile(row.AuthorUser), Tags: tags, Domains: domains, Pin: s.articlePin(row.Pin), CreatedBy: row.CreatedBy, UpdatedBy: row.UpdatedBy}
	if row.LastReplyAt != nil {
		out.LastReplyAt = timestamppb.New(*row.LastReplyAt)
	}
	if row.CreatedAt != nil {
		out.CreatedAt = timestamppb.New(*row.CreatedAt)
	}
	if row.UpdatedAt != nil {
		out.UpdatedAt = timestamppb.New(*row.UpdatedAt)
	}
	if row.PublishedAt != nil {
		out.PublishedAt = timestamppb.New(*row.PublishedAt)
	}
	if row.EditedAt != nil {
		out.EditedAt = timestamppb.New(*row.EditedAt)
	}
	return out
}

func (s *ContentArticleService) articleDetail(row *model.ArticleDetail) *bbscontentv1.ArticleDetail {
	if row == nil {
		return nil
	}
	postscripts := make([]*bbscontentv1.ArticlePostscript, 0, len(row.Postscripts))
	for _, item := range row.Postscripts {
		postscripts = append(postscripts, s.articlePostscript(item))
	}
	tags := make([]*bbscontentv1.ArticleTag, 0, len(row.Tags))
	for _, item := range row.Tags {
		tags = append(tags, &bbscontentv1.ArticleTag{Id: item.ID, Code: item.Code, Name: item.Name, Icon: item.Icon, DomainId: item.DomainID})
	}
	domains := make([]*bbscontentv1.ArticleDomain, 0, len(row.Domains))
	for _, item := range row.Domains {
		domains = append(domains, &bbscontentv1.ArticleDomain{Id: item.ID, Code: item.Code, Name: item.Name, Icon: item.Icon, Url: item.URL})
	}
	var viewerActionState *bbscontentv1.ArticleViewerActionState
	if row.ViewerActionState != nil {
		viewerActionState = &bbscontentv1.ArticleViewerActionState{Liked: row.ViewerActionState.Liked, Thanked: row.ViewerActionState.Thanked, Collected: row.ViewerActionState.Collected, Rewarded: row.ViewerActionState.Rewarded, Watched: row.ViewerActionState.Watched}
	}
	out := &bbscontentv1.ArticleDetail{Id: row.ID, Title: row.Title, Content: row.Content, ContentRender: row.ContentRender, HasPostscript: row.HasPostscript, HasReward: row.HasReward, RewardContent: row.RewardContent, RewardContentRender: row.RewardContentRender, RewardPoints: row.RewardPoints, PublishStatus: bbscontentv1enum.ArticlePublishStatus(row.PublishStatus), Visibility: bbscontentv1enum.ArticleVisibility(row.Visibility), Restriction: bbscontentv1enum.ContentRestriction(row.Restriction), Type: bbscontentv1enum.ArticleType(row.Type), Statement: row.Statement, Commentable: row.Commentable, ViewCount: row.ViewCount, ThankCount: row.ThankCount, LikeCount: row.LikeCount, CollectCount: row.CollectCount, WatchCount: row.WatchCount, RewardCount: row.RewardCount, ReplyCount: row.ReplyCount, CoverImageUrl: row.CoverImageURL, ViewerActionState: viewerActionState, LastReplyUser: s.accountProfile(row.LastReplyUser), Postscripts: postscripts, AuthorUser: s.accountProfile(row.AuthorUser), Tags: tags, Domains: domains, City: row.City, AcceptedCommentId: row.AcceptedCommentID, Poll: s.articlePoll(row.Poll), Pin: s.articlePin(row.Pin), CreatedBy: row.CreatedBy, UpdatedBy: row.UpdatedBy}
	out.Lottery = s.articleLottery(row.Lottery)
	if row.LastReplyAt != nil {
		out.LastReplyAt = timestamppb.New(*row.LastReplyAt)
	}
	if row.CreatedAt != nil {
		out.CreatedAt = timestamppb.New(*row.CreatedAt)
	}
	if row.UpdatedAt != nil {
		out.UpdatedAt = timestamppb.New(*row.UpdatedAt)
	}
	if row.PublishedAt != nil {
		out.PublishedAt = timestamppb.New(*row.PublishedAt)
	}
	if row.EditedAt != nil {
		out.EditedAt = timestamppb.New(*row.EditedAt)
	}
	return out
}

func (*ContentArticleService) articleLotteryDraft(row *bbscontentv1.ArticleLotteryDraft) *model.ArticleLotteryDraft {
	if row == nil || row.GetDrawAt() == nil {
		return nil
	}
	prizes := make([]*model.ArticleLotteryPrizeDraft, 0, len(row.GetPrizes()))
	for _, prize := range row.GetPrizes() {
		if prize != nil {
			prizes = append(prizes, &model.ArticleLotteryPrizeDraft{Name: prize.GetName(), Description: prize.Description, WinnerLimit: prize.GetWinnerLimit()})
		}
	}
	return &model.ArticleLotteryDraft{Prizes: prizes, DrawAt: row.GetDrawAt().AsTime()}
}

func (s *ContentArticleService) articleLottery(row *model.ArticleLottery) *bbscontentv1.ArticleLottery {
	if row == nil {
		return nil
	}
	lottery := &bbscontentv1.ArticleLottery{EntryCount: row.EntryCount, Entered: row.Entered, Prizes: make([]*bbscontentv1.ArticleLotteryPrize, 0, len(row.Prizes))}
	if !row.DrawAt.IsZero() {
		lottery.DrawAt = timestamppb.New(row.DrawAt)
	}
	if row.DrawnAt != nil {
		lottery.DrawnAt = timestamppb.New(*row.DrawnAt)
	}
	for _, prize := range row.Prizes {
		if prize != nil {
			users := make([]*bbscontentv1.AccountProfile, 0, len(prize.WinnerUsers))
			for _, user := range prize.WinnerUsers {
				users = append(users, s.accountProfile(user))
			}
			lottery.Prizes = append(lottery.Prizes, &bbscontentv1.ArticleLotteryPrize{Id: prize.ID, Name: prize.Name, Description: prize.Description, WinnerLimit: prize.WinnerLimit, WinnerUsers: users})
		}
	}
	return lottery
}

func (*ContentArticleService) articlePoll(row *model.ArticlePoll) *bbscontentv1.ArticlePoll {
	if row == nil {
		return nil
	}
	poll := &bbscontentv1.ArticlePoll{MaxChoices: row.MaxChoices, ParticipantCount: row.ParticipantCount, TotalVoteCount: row.TotalVoteCount, SelectedOptionIds: row.SelectedOptionIDs, ResultVisible: row.ResultVisible, Options: make([]*bbscontentv1.ArticlePollOption, 0, len(row.Options))}
	if !row.EndsAt.IsZero() {
		poll.EndsAt = timestamppb.New(row.EndsAt)
	}
	for _, option := range row.Options {
		if option != nil {
			poll.Options = append(poll.Options, &bbscontentv1.ArticlePollOption{Id: option.ID, Content: option.Content, VoteCount: option.VoteCount})
		}
	}
	return poll
}

func (*ContentArticleService) articlePin(row *model.ArticlePin) *bbscontentv1.ArticlePin {
	if row == nil {
		return &bbscontentv1.ArticlePin{}
	}
	pin := &bbscontentv1.ArticlePin{IsPinned: row.IsPinned, Rank: row.Rank}
	if row.PinnedAt != nil {
		pin.PinnedAt = timestamppb.New(*row.PinnedAt)
	}
	if row.Duration != nil {
		pin.Duration = durationpb.New(*row.Duration)
	}
	return pin
}
func (s *ContentArticleService) articlePostscript(row *model.ArticlePostscript) *bbscontentv1.ArticlePostscript {
	if row == nil {
		return nil
	}
	out := &bbscontentv1.ArticlePostscript{Id: row.ID, ArticleId: row.ArticleID, Content: row.Content, ContentRender: row.ContentRender, Restriction: bbscontentv1enum.ContentRestriction(row.Restriction), CreatedBy: row.CreatedBy, UpdatedBy: row.UpdatedBy}
	if row.CreatedAt != nil {
		out.CreatedAt = timestamppb.New(*row.CreatedAt)
	}
	if row.UpdatedAt != nil {
		out.UpdatedAt = timestamppb.New(*row.UpdatedAt)
	}
	return out
}
func (s *ContentArticleService) accountProfile(row *model.AccountProfile) *bbscontentv1.AccountProfile {
	if row == nil {
		return nil
	}
	out := &bbscontentv1.AccountProfile{Id: row.ID, Name: row.Name, Nickname: row.Nickname, Url: row.URL, AvatarUrl: row.AvatarURL, Introduction: row.Introduction, Mbti: row.MBTI, Status: bbsuserv1enum.AccountStatus(row.Status), FollowCount: row.FollowCount, FollowerCount: row.FollowerCount}
	if row.CreatedAt != nil {
		out.CreatedAt = timestamppb.New(*row.CreatedAt)
	}
	if row.UpdatedAt != nil {
		out.UpdatedAt = timestamppb.New(*row.UpdatedAt)
	}
	return out
}
