package usecase

import (
	"context"
	"fmt"

	commonmodel "common/pkg/model"
	utilent "common/pkg/util/ent"

	"notify/internal/biz/contract/repository"
	"notify/internal/biz/model"
	notifyenum "notify/internal/enum"
)

type StationTemplateUsecase struct {
	tx           utilent.TxFunc
	ruleRepo     repository.NotificationRuleRepo
	templateRepo repository.NotificationStationTemplateRepo
	versionRepo  repository.NotificationStationTemplateVersionRepo
}

func NewStationTemplateUsecase(tx utilent.TxFunc, ruleRepo repository.NotificationRuleRepo, templateRepo repository.NotificationStationTemplateRepo, versionRepo repository.NotificationStationTemplateVersionRepo) *StationTemplateUsecase {
	return &StationTemplateUsecase{tx: tx, ruleRepo: ruleRepo, templateRepo: templateRepo, versionRepo: versionRepo}
}

type PageStationTemplatesReq struct {
	Page             *commonmodel.PageReq
	NotificationType *notifyenum.NotificationType
	Language         *notifyenum.Language
}

type PageStationTemplatesResp struct {
	Rows []*model.NotificationStationTemplateRow
	Page *commonmodel.PageResp
}

func (u *StationTemplateUsecase) Page(ctx context.Context, req *PageStationTemplatesReq) (*PageStationTemplatesResp, error) {
	if req == nil {
		req = &PageStationTemplatesReq{}
	}
	channel := notifyenum.NotificationChannelStation
	page, err := u.ruleRepo.Page(ctx, &repository.NotificationRuleReq{NotificationType: req.NotificationType, Channel: &channel, Language: req.Language}, req.Page)
	if err != nil {
		return nil, err
	}
	rows := make([]*model.NotificationStationTemplateRow, 0, len(page.Rows))
	for _, rule := range page.Rows {
		template, err := u.templateRepo.Get(ctx, &repository.NotificationStationTemplateReq{RuleID: &rule.ID})
		if err != nil {
			return nil, err
		}
		if template == nil {
			return nil, fmt.Errorf("station template for rule %d was not found", rule.ID)
		}
		version, err := u.versionRepo.Get(ctx, &repository.NotificationStationTemplateVersionReq{RuleID: rule.ID})
		if err != nil {
			return nil, err
		}
		versionNumber := int64(1)
		if version != nil {
			versionNumber = version.Version
		}
		rows = append(rows, &model.NotificationStationTemplateRow{Rule: rule, Template: template, Version: versionNumber})
	}
	return &PageStationTemplatesResp{Rows: rows, Page: page.Page}, nil
}

type UpdateStationTemplateReq struct {
	RuleID          int64
	TitleTemplate   string
	ContentTemplate string
	OperatorID      int64
}

func (u *StationTemplateUsecase) Update(ctx context.Context, req *UpdateStationTemplateReq) (int64, error) {
	if req == nil || req.RuleID <= 0 || req.OperatorID <= 0 {
		return 0, fmt.Errorf("invalid station template update request")
	}
	var version int64
	err := u.tx(ctx, func(txCtx context.Context) error {
		if err := u.ruleRepo.Lock(txCtx, req.RuleID); err != nil {
			return err
		}
		rule, err := u.ruleRepo.Get(txCtx, &repository.NotificationRuleReq{ID: &req.RuleID})
		if err != nil || rule == nil {
			if err != nil {
				return err
			}
			return fmt.Errorf("notification rule %d was not found", req.RuleID)
		}
		if rule.Channel != notifyenum.NotificationChannelStation {
			return fmt.Errorf("notification rule %d is not a station template", rule.ID)
		}
		current, err := u.versionRepo.Get(txCtx, &repository.NotificationStationTemplateVersionReq{RuleID: rule.ID})
		if err != nil {
			return err
		}
		version = 1
		if current != nil {
			version = current.Version + 1
		}
		_, err = u.templateRepo.Upsert(txCtx, &model.NotificationStationTemplate{RuleID: rule.ID, TitleTemplate: req.TitleTemplate, ContentTemplate: req.ContentTemplate, UpdatedByID: req.OperatorID})
		if err != nil {
			return err
		}
		_, err = u.versionRepo.Create(txCtx, &model.NotificationStationTemplateVersion{RuleID: rule.ID, Version: version, TitleTemplate: req.TitleTemplate, ContentTemplate: req.ContentTemplate, CreatedByID: req.OperatorID, UpdatedByID: req.OperatorID})
		return err
	})
	return version, err
}

type PageStationTemplateVersionsReq struct {
	RuleID int64
	Page   *commonmodel.PageReq
}

type PageStationTemplateVersionsResp struct {
	Rows []*model.NotificationStationTemplateVersion
	Page *commonmodel.PageResp
}

func (u *StationTemplateUsecase) PageVersions(ctx context.Context, req *PageStationTemplateVersionsReq) (*PageStationTemplateVersionsResp, error) {
	rule, err := u.ruleRepo.Get(ctx, &repository.NotificationRuleReq{ID: &req.RuleID})
	if err != nil {
		return nil, err
	}
	if rule == nil || rule.Channel != notifyenum.NotificationChannelStation {
		return nil, fmt.Errorf("notification rule %d is not a station template", req.RuleID)
	}
	page, err := u.versionRepo.Page(ctx, &repository.NotificationStationTemplateVersionReq{RuleID: rule.ID}, req.Page)
	if err != nil {
		return nil, err
	}
	return &PageStationTemplateVersionsResp{Rows: page.Rows, Page: page.Page}, nil
}
