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

type EmailTemplateUsecase struct {
	tx           utilent.TxFunc
	ruleRepo     repository.NotificationRuleRepo
	templateRepo repository.NotificationEmailTemplateRepo
	versionRepo  repository.NotificationEmailTemplateVersionRepo
}

func NewEmailTemplateUsecase(tx utilent.TxFunc, ruleRepo repository.NotificationRuleRepo, templateRepo repository.NotificationEmailTemplateRepo, versionRepo repository.NotificationEmailTemplateVersionRepo) *EmailTemplateUsecase {
	return &EmailTemplateUsecase{tx: tx, ruleRepo: ruleRepo, templateRepo: templateRepo, versionRepo: versionRepo}
}

type PageEmailTemplatesReq struct {
	Page             *commonmodel.PageReq
	NotificationType *notifyenum.NotificationType
	Language         *notifyenum.Language
}

type PageEmailTemplatesResp struct {
	Rows []*model.NotificationEmailTemplateRow
	Page *commonmodel.PageResp
}

func (u *EmailTemplateUsecase) Page(ctx context.Context, req *PageEmailTemplatesReq) (*PageEmailTemplatesResp, error) {
	if req == nil {
		req = &PageEmailTemplatesReq{}
	}
	channel := notifyenum.NotificationChannelEmail
	page, err := u.ruleRepo.Page(ctx, &repository.NotificationRuleReq{NotificationType: req.NotificationType, Channel: &channel, Language: req.Language}, req.Page)
	if err != nil {
		return nil, err
	}
	rows := make([]*model.NotificationEmailTemplateRow, 0, len(page.Rows))
	for _, rule := range page.Rows {
		template, err := u.templateRepo.Get(ctx, &repository.NotificationEmailTemplateReq{RuleID: &rule.ID})
		if err != nil {
			return nil, err
		}
		if template == nil {
			return nil, fmt.Errorf("email template for rule %d was not found", rule.ID)
		}
		version, err := u.versionRepo.Get(ctx, &repository.NotificationEmailTemplateVersionReq{RuleID: rule.ID})
		if err != nil {
			return nil, err
		}
		versionNumber := int64(1)
		if version != nil {
			versionNumber = version.Version
		}
		rows = append(rows, &model.NotificationEmailTemplateRow{Rule: rule, Template: template, Version: versionNumber})
	}
	return &PageEmailTemplatesResp{Rows: rows, Page: page.Page}, nil
}

type UpdateEmailTemplateReq struct {
	RuleID          int64
	SubjectTemplate string
	BodyTemplate    string
	ContentType     string
	OperatorID      int64
}

func (u *EmailTemplateUsecase) Update(ctx context.Context, req *UpdateEmailTemplateReq) (int64, error) {
	if req == nil || req.RuleID <= 0 || req.OperatorID <= 0 {
		return 0, fmt.Errorf("invalid email template update request")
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
		if rule.Channel != notifyenum.NotificationChannelEmail {
			return fmt.Errorf("notification rule %d is not an email template", rule.ID)
		}
		current, err := u.versionRepo.Get(txCtx, &repository.NotificationEmailTemplateVersionReq{RuleID: rule.ID})
		if err != nil {
			return err
		}
		version = 1
		if current != nil {
			version = current.Version + 1
		}
		contentType := req.ContentType
		if contentType == "" {
			currentTemplate, err := u.templateRepo.Get(txCtx, &repository.NotificationEmailTemplateReq{RuleID: &rule.ID})
			if err != nil {
				return err
			}
			if currentTemplate != nil {
				contentType = currentTemplate.ContentType
			}
		}
		if contentType == "" {
			contentType = "text/plain"
		}
		template := &model.NotificationEmailTemplate{RuleID: rule.ID, SubjectTemplate: req.SubjectTemplate, BodyTemplate: req.BodyTemplate, ContentType: contentType, UpdatedByID: req.OperatorID}
		if _, err := u.templateRepo.Upsert(txCtx, template); err != nil {
			return err
		}
		_, err = u.versionRepo.Create(txCtx, &model.NotificationEmailTemplateVersion{RuleID: rule.ID, Version: version, SubjectTemplate: template.SubjectTemplate, BodyTemplate: template.BodyTemplate, ContentType: template.ContentType, CreatedByID: req.OperatorID, UpdatedByID: req.OperatorID})
		return err
	})
	return version, err
}

type PageEmailTemplateVersionsReq struct {
	RuleID int64
	Page   *commonmodel.PageReq
}
type PageEmailTemplateVersionsResp struct {
	Rows []*model.NotificationEmailTemplateVersion
	Page *commonmodel.PageResp
}

func (u *EmailTemplateUsecase) PageVersions(ctx context.Context, req *PageEmailTemplateVersionsReq) (*PageEmailTemplateVersionsResp, error) {
	rule, err := u.ruleRepo.Get(ctx, &repository.NotificationRuleReq{ID: &req.RuleID})
	if err != nil {
		return nil, err
	}
	if rule == nil || rule.Channel != notifyenum.NotificationChannelEmail {
		return nil, fmt.Errorf("notification rule %d is not an email template", req.RuleID)
	}
	page, err := u.versionRepo.Page(ctx, &repository.NotificationEmailTemplateVersionReq{RuleID: rule.ID}, req.Page)
	if err != nil {
		return nil, err
	}
	return &PageEmailTemplateVersionsResp{Rows: page.Rows, Page: page.Page}, nil
}
