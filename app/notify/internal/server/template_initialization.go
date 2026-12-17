package server

import (
	"context"

	"notify/internal/biz/usecase"
)

type TemplateInitializationServer struct {
	templateUsecase   *usecase.TemplateUsecase
	templateProviders []usecase.NotificationTemplateProvider
}

func NewTemplateInitializationServer(
	templateUsecase *usecase.TemplateUsecase,
	templateProviders []usecase.NotificationTemplateProvider,
) *TemplateInitializationServer {
	return &TemplateInitializationServer{
		templateUsecase:   templateUsecase,
		templateProviders: templateProviders,
	}
}

func (s *TemplateInitializationServer) Start(ctx context.Context) error {
	if s == nil || s.templateUsecase == nil {
		return nil
	}
	return s.templateUsecase.InitDefaultTemplates(ctx, s.templateProviders)
}

func (s *TemplateInitializationServer) Stop(ctx context.Context) error {
	return nil
}
