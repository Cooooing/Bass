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

type LarkWebhookTemplateUsecase struct {
	tx           utilent.TxFunc
	ruleRepo     repository.NotificationRuleRepo
	templateRepo repository.NotificationLarkWebhookTemplateRepo
	versionRepo  repository.NotificationLarkWebhookTemplateVersionRepo
}

func NewLarkWebhookTemplateUsecase(tx utilent.TxFunc, ruleRepo repository.NotificationRuleRepo, templateRepo repository.NotificationLarkWebhookTemplateRepo, versionRepo repository.NotificationLarkWebhookTemplateVersionRepo) *LarkWebhookTemplateUsecase {
	return &LarkWebhookTemplateUsecase{tx: tx, ruleRepo: ruleRepo, templateRepo: templateRepo, versionRepo: versionRepo}
}

type PageLarkWebhookTemplatesReq struct {
	Page             *commonmodel.PageReq
	NotificationType *notifyenum.NotificationType
	Language         *notifyenum.Language
}

type PageLarkWebhookTemplatesResp struct {
	Rows []*model.NotificationLarkWebhookTemplateRow
	Page *commonmodel.PageResp
}

func (u *LarkWebhookTemplateUsecase) Page(ctx context.Context, req *PageLarkWebhookTemplatesReq) (*PageLarkWebhookTemplatesResp, error) {
	if req == nil {
		req = &PageLarkWebhookTemplatesReq{}
	}
	channel := notifyenum.NotificationChannelLarkWebhook
	page, err := u.ruleRepo.Page(ctx, &repository.NotificationRuleReq{NotificationType: req.NotificationType, Channel: &channel, Language: req.Language}, req.Page)
	if err != nil {
		return nil, err
	}
	rows := make([]*model.NotificationLarkWebhookTemplateRow, 0, len(page.Rows))
	for _, rule := range page.Rows {
		template, err := u.templateRepo.Get(ctx, &repository.NotificationLarkWebhookTemplateReq{RuleID: &rule.ID})
		if err != nil {
			return nil, err
		}
		if template == nil {
			return nil, fmt.Errorf("lark webhook template for rule %d was not found", rule.ID)
		}
		version, err := u.versionRepo.Get(ctx, &repository.NotificationLarkWebhookTemplateVersionReq{RuleID: rule.ID})
		if err != nil {
			return nil, err
		}
		versionNumber := int64(1)
		if version != nil {
			versionNumber = version.Version
		}
		rows = append(rows, &model.NotificationLarkWebhookTemplateRow{Rule: rule, Template: template, Version: versionNumber})
	}
	return &PageLarkWebhookTemplatesResp{Rows: rows, Page: page.Page}, nil
}

type UpdateLarkWebhookTemplateReq struct {
	RuleID          int64
	WebhookID       string
	Token           string
	Secret          string
	MsgType         string
	ContentTemplate string
	OperatorID      int64
}

func (u *LarkWebhookTemplateUsecase) Update(ctx context.Context, req *UpdateLarkWebhookTemplateReq) (int64, error) {
	if req == nil || req.RuleID <= 0 || req.OperatorID <= 0 {
		return 0, fmt.Errorf("invalid Lark webhook template update request")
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
		if rule.Channel != notifyenum.NotificationChannelLarkWebhook {
			return fmt.Errorf("notification rule %d is not a Lark webhook template", rule.ID)
		}
		current, err := u.versionRepo.Get(txCtx, &repository.NotificationLarkWebhookTemplateVersionReq{RuleID: rule.ID})
		if err != nil {
			return err
		}
		version = 1
		if current != nil {
			version = current.Version + 1
		}
		template := &model.NotificationLarkWebhookTemplate{RuleID: rule.ID, WebhookID: req.WebhookID, Token: req.Token, Secret: req.Secret, MsgType: req.MsgType, ContentTemplate: req.ContentTemplate, UpdatedByID: req.OperatorID}
		if _, err := u.templateRepo.Upsert(txCtx, template); err != nil {
			return err
		}
		_, err = u.versionRepo.Create(txCtx, &model.NotificationLarkWebhookTemplateVersion{RuleID: rule.ID, Version: version, WebhookID: template.WebhookID, Token: template.Token, Secret: template.Secret, MsgType: template.MsgType, ContentTemplate: template.ContentTemplate, CreatedByID: req.OperatorID, UpdatedByID: req.OperatorID})
		return err
	})
	return version, err
}

type PageLarkWebhookTemplateVersionsReq struct {
	RuleID int64
	Page   *commonmodel.PageReq
}
type PageLarkWebhookTemplateVersionsResp struct {
	Rows []*model.NotificationLarkWebhookTemplateVersion
	Page *commonmodel.PageResp
}

func (u *LarkWebhookTemplateUsecase) PageVersions(ctx context.Context, req *PageLarkWebhookTemplateVersionsReq) (*PageLarkWebhookTemplateVersionsResp, error) {
	rule, err := u.ruleRepo.Get(ctx, &repository.NotificationRuleReq{ID: &req.RuleID})
	if err != nil {
		return nil, err
	}
	if rule == nil || rule.Channel != notifyenum.NotificationChannelLarkWebhook {
		return nil, fmt.Errorf("notification rule %d is not a Lark webhook template", req.RuleID)
	}
	page, err := u.versionRepo.Page(ctx, &repository.NotificationLarkWebhookTemplateVersionReq{RuleID: rule.ID}, req.Page)
	if err != nil {
		return nil, err
	}
	return &PageLarkWebhookTemplateVersionsResp{Rows: page.Rows, Page: page.Page}, nil
}
