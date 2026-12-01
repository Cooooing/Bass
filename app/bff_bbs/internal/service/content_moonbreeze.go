package service

import (
	"common/pkg/apperror"
	"common/pkg/constant"
	commonmodel "common/pkg/model"
	"common/pkg/server"
	"common/pkg/util"
	bbscontentv1 "common/proto/gen/bff_bbs/content/v1"
	bbsuserv1enum "common/proto/gen/bff_bbs/user/enum/v1"
	cerrors "common/proto/gen/common/errors/v1"
	"context"

	"bff_bbs/internal/biz/model"
	"bff_bbs/internal/biz/usecase"

	"github.com/go-kratos/kratos/v3/transport/grpc"
	"github.com/go-kratos/kratos/v3/transport/http"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type ContentMoonbreezeService struct {
	bbscontentv1.UnimplementedMoonbreezeServiceServer
	moonbreezeUsecase *usecase.ContentMoonbreezeUsecase
}

func NewContentMoonbreezeService(moonbreezeUsecase *usecase.ContentMoonbreezeUsecase) *ContentMoonbreezeService {
	return &ContentMoonbreezeService{
		moonbreezeUsecase: moonbreezeUsecase,
	}
}

func (s *ContentMoonbreezeService) RegisterGrpc(gs *grpc.Server) {}

func (s *ContentMoonbreezeService) RegisterHTTP(hs *http.Server) {
	bbscontentv1.RegisterMoonbreezeServiceHTTPServer(hs, s)
}

func (s *ContentMoonbreezeService) CreateMoonbreeze(
	ctx context.Context,
	req *bbscontentv1.CreateMoonbreeze_Req,
) (*bbscontentv1.CreateMoonbreeze_Resp, error) {
	user, ok := util.GetContextValue[*commonmodel.User](ctx, constant.CtxUserInfo)
	if !ok || user == nil {
		return nil, apperror.New(cerrors.BusinessErrorCode_BUSINESS_ERROR_CODE_USER_TOKEN_REQUIRED)
	}
	row, err := s.moonbreezeUsecase.Create(ctx, &usecase.CreateMoonbreezeReq{
		UserID:  user.ID,
		Content: req.GetContent(),
		IP:      server.ClientIP(ctx),
	})
	if err != nil {
		return nil, err
	}
	return &bbscontentv1.CreateMoonbreeze_Resp{Moonbreeze: s.moonbreezeView(row)}, nil
}

func (s *ContentMoonbreezeService) PagePublicMoonbreezes(
	ctx context.Context,
	req *bbscontentv1.PagePublicMoonbreezes_Req,
) (*bbscontentv1.PagePublicMoonbreezes_Resp, error) {
	page, err := s.moonbreezeUsecase.Page(ctx, &usecase.PageMoonbreezesReq{
		ViewerID: s.currentUserID(ctx),
		Cursor:   req.Cursor,
		Size:     req.GetSize(),
	})
	if err != nil {
		return nil, err
	}
	rows, nextCursor := s.pageRows(page)
	return &bbscontentv1.PagePublicMoonbreezes_Resp{Rows: rows, NextCursor: nextCursor}, nil
}

func (s *ContentMoonbreezeService) PageWatchingMoonbreezes(
	ctx context.Context,
	req *bbscontentv1.PageWatchingMoonbreezes_Req,
) (*bbscontentv1.PageWatchingMoonbreezes_Resp, error) {
	viewerID := s.currentUserID(ctx)
	page, err := s.moonbreezeUsecase.PageWatching(ctx, viewerID, req.Cursor, req.GetSize())
	if err != nil {
		return nil, err
	}
	rows, nextCursor := s.pageRows(page)
	return &bbscontentv1.PageWatchingMoonbreezes_Resp{Rows: rows, NextCursor: nextCursor}, nil
}

func (s *ContentMoonbreezeService) PageMemberMoonbreezes(
	ctx context.Context,
	req *bbscontentv1.PageMemberMoonbreezes_Req,
) (*bbscontentv1.PageMemberMoonbreezes_Resp, error) {
	viewerID := s.currentUserID(ctx)
	page, err := s.moonbreezeUsecase.PageMember(ctx, &usecase.PageMemberReq{ViewerID: viewerID, Name: req.GetName(), Cursor: req.Cursor, Size: req.GetSize()})
	if err != nil {
		return nil, err
	}
	rows, nextCursor := s.pageRows(page)
	return &bbscontentv1.PageMemberMoonbreezes_Resp{Rows: rows, NextCursor: nextCursor}, nil
}

func (s *ContentMoonbreezeService) pageRows(page *model.PageMoonbreezesResp) ([]*bbscontentv1.Moonbreeze, *string) {
	rows := make([]*bbscontentv1.Moonbreeze, 0, len(page.Rows))
	for _, row := range page.Rows {
		rows = append(rows, s.moonbreezeView(row))
	}
	return rows, page.NextCursor
}

func (*ContentMoonbreezeService) moonbreezeView(row *model.Moonbreeze) *bbscontentv1.Moonbreeze {
	if row == nil {
		return nil
	}
	view := &bbscontentv1.Moonbreeze{
		Id:      row.ID,
		Content: row.Content,
	}
	if author := row.Author; author != nil {
		view.Author = &bbscontentv1.AccountProfile{
			Id:        author.ID,
			Name:      author.Name,
			Nickname:  author.Nickname,
			AvatarUrl: author.AvatarURL,
			Status:    bbsuserv1enum.AccountStatus(author.Status),
		}
	}
	if row.CreatedAt != nil {
		view.CreatedAt = timestamppb.New(*row.CreatedAt)
	}
	if row.ShowCity {
		view.City = row.City
	}
	return view
}

func (*ContentMoonbreezeService) currentUserID(ctx context.Context) int64 {
	if user, ok := util.GetContextValue[*commonmodel.User](ctx, constant.CtxUserInfo); ok && user != nil {
		return user.ID
	}
	return 0
}
