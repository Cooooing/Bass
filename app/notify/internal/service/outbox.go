package service

import (
	"context"
	"time"

	v1 "common/proto/gen/notify/v1"

	"notify/internal/biz/usecase"

	"github.com/go-kratos/kratos/v3/transport/grpc"
	"github.com/go-kratos/kratos/v3/transport/http"
)

type OutboxService struct {
	v1.UnimplementedOutboxServiceServer
	outboxUsecase *usecase.OutboxUsecase
}

func NewOutboxService(outboxUsecase *usecase.OutboxUsecase) *OutboxService {
	return &OutboxService{outboxUsecase: outboxUsecase}
}

func (s *OutboxService) RegisterGrpc(gs *grpc.Server) {
	v1.RegisterOutboxServiceServer(gs, s)
}

func (*OutboxService) RegisterHTTP(*http.Server) {}

func (s *OutboxService) PublishOutboxEvent(ctx context.Context, req *v1.PublishOutboxEvent_Req) (*v1.PublishOutboxEvent_Resp, error) {
	var timeout time.Duration
	if req.GetPublishTimeout() != nil {
		timeout = req.GetPublishTimeout().AsDuration()
	}
	resp, err := s.outboxUsecase.Publish(ctx, &usecase.PublishOutboxEventReq{
		ID: req.GetId(), PublishTimeout: timeout, MaxRetry: req.GetMaxRetry(),
	})
	if err != nil {
		return nil, err
	}
	return &v1.PublishOutboxEvent_Resp{Published: resp.Published, Skipped: resp.Skipped}, nil
}

func (s *OutboxService) PublishOutboxEvents(ctx context.Context, req *v1.PublishOutboxEvents_Req) (*v1.PublishOutboxEvents_Resp, error) {
	var timeout time.Duration
	if req.GetPublishTimeout() != nil {
		timeout = req.GetPublishTimeout().AsDuration()
	}
	resp, err := s.outboxUsecase.PublishBatch(ctx, &usecase.PublishOutboxEventsReq{
		Limit: int(req.GetLimit()), PublishTimeout: timeout, MaxRetry: req.GetMaxRetry(),
	})
	if err != nil {
		return nil, err
	}
	return &v1.PublishOutboxEvents_Resp{
		Claimed: resp.Claimed, Published: resp.Published, Failed: resp.Failed, Skipped: resp.Skipped,
	}, nil
}
