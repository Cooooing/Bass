package service

import (
	contentv1 "common/proto/gen/content/v1"
	"context"

	"github.com/go-kratos/kratos/v3/transport/grpc"
	"github.com/go-kratos/kratos/v3/transport/http"

	"content/internal/biz/usecase"
)

type TCCArticlePinService struct {
	contentv1.UnimplementedTCCArticlePinServiceServer
	usecase *usecase.TCCArticlePinUsecase
}

func NewTCCArticlePinService(usecase *usecase.TCCArticlePinUsecase) *TCCArticlePinService {
	return &TCCArticlePinService{usecase: usecase}
}
func (s *TCCArticlePinService) RegisterGrpc(server *grpc.Server) {
	contentv1.RegisterTCCArticlePinServiceServer(server, s)
}
func (*TCCArticlePinService) RegisterHTTP(*http.Server) {}
func (s *TCCArticlePinService) Try(ctx context.Context, req *contentv1.TCCArticlePin_Req) (*contentv1.TCCArticlePin_Resp, error) {
	return &contentv1.TCCArticlePin_Resp{}, s.usecase.Try(ctx, req)
}
func (s *TCCArticlePinService) Confirm(ctx context.Context, req *contentv1.TCCArticlePin_Req) (*contentv1.TCCArticlePin_Resp, error) {
	return &contentv1.TCCArticlePin_Resp{}, s.usecase.Confirm(ctx, req)
}
func (s *TCCArticlePinService) Cancel(ctx context.Context, req *contentv1.TCCArticlePin_Req) (*contentv1.TCCArticlePin_Resp, error) {
	return &contentv1.TCCArticlePin_Resp{}, s.usecase.Cancel(ctx, req)
}
