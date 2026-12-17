package server

import (
	"context"

	"notify/internal/biz/usecase"
)

type Consumer struct {
	consumerUsecase *usecase.ConsumerUsecase
}

func NewConsumer(consumerUsecase *usecase.ConsumerUsecase) *Consumer {
	return &Consumer{consumerUsecase: consumerUsecase}
}

func (c *Consumer) Start(ctx context.Context) error {
	return c.consumerUsecase.Start(ctx)
}

func (c *Consumer) Stop(ctx context.Context) error {
	return c.consumerUsecase.Stop(ctx)
}
