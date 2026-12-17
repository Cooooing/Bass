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

type TencentSMSTemplateUsecase struct {
	tx           utilent.TxFunc
	ruleRepo     repository.NotificationRuleRepo
	templateRepo repository.NotificationTencentSMSTemplateRepo
	versionRepo  repository.NotificationTencentSMSTemplateVersionRepo
}

func NewTencentSMSTemplateUsecase(tx utilent.TxFunc, ruleRepo repository.NotificationRuleRepo, templateRepo repository.NotificationTencentSMSTemplateRepo, versionRepo repository.NotificationTencentSMSTemplateVersionRepo) *TencentSMSTemplateUsecase {
	return &TencentSMSTemplateUsecase{tx: tx, ruleRepo: ruleRepo, templateRepo: templateRepo, versionRepo: versionRepo}
}

type PageTencentSMSTemplatesReq struct {
	Page             *commonmodel.PageReq
	NotificationType *notifyenum.NotificationType
	Language         *notifyenum.Language
}

type PageTencentSMSTemplatesResp struct {
	Rows []*model.NotificationTencentSMSTemplateRow
	Page *commonmodel.PageResp
}

func (u *TencentSMSTemplateUsecase) Page(ctx context.Context, req *PageTencentSMSTemplatesReq) (*PageTencentSMSTemplatesResp, error) {
	if req == nil {
		req = &PageTencentSMSTemplatesReq{}
	}
	channel := notifyenum.NotificationChannelTencentSMS
	page, err := u.ruleRepo.Page(ctx, &repository.NotificationRuleReq{NotificationType: req.NotificationType, Channel: &channel, Language: req.Language}, req.Page)
	if err != nil {
		return nil, err
	}
	rows := make([]*model.NotificationTencentSMSTemplateRow, 0, len(page.Rows))
	for _, rule := range page.Rows {
		template, err := u.templateRepo.Get(ctx, &repository.NotificationTencentSMSTemplateReq{RuleID: &rule.ID})
		if err != nil {
			return nil, err
		}
		if template == nil {
			return nil, fmt.Errorf("tencent SMS template for rule %d was not found", rule.ID)
		}
		version, err := u.versionRepo.Get(ctx, &repository.NotificationTencentSMSTemplateVersionReq{RuleID: rule.ID})
		if err != nil {
			return nil, err
		}
		versionNumber := int64(1)
		if version != nil {
			versionNumber = version.Version
		}
		rows = append(rows, &model.NotificationTencentSMSTemplateRow{Rule: rule, Template: template, Version: versionNumber})
	}
	return &PageTencentSMSTemplatesResp{Rows: rows, Page: page.Page}, nil
}

type UpdateTencentSMSTemplateReq struct {
	RuleID             int64
	SMSSDKAppID        string
	SignName           string
	ProviderTemplateID string
	ParamTemplates     []string
	OperatorID         int64
}

func (u *TencentSMSTemplateUsecase) Update(ctx context.Context, req *UpdateTencentSMSTemplateReq) (int64, error) {
	if req == nil || req.RuleID <= 0 || req.OperatorID <= 0 {
		return 0, fmt.Errorf("invalid Tencent SMS template update request")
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
		if rule.Channel != notifyenum.NotificationChannelTencentSMS {
			return fmt.Errorf("notification rule %d is not a Tencent SMS template", rule.ID)
		}
		current, err := u.versionRepo.Get(txCtx, &repository.NotificationTencentSMSTemplateVersionReq{RuleID: rule.ID})
		if err != nil {
			return err
		}
		version = 1
		if current != nil {
			version = current.Version + 1
		}
		template := &model.NotificationTencentSMSTemplate{RuleID: rule.ID, SMSSDKAppID: req.SMSSDKAppID, SignName: req.SignName, ProviderTemplateID: req.ProviderTemplateID, ParamTemplates: req.ParamTemplates, UpdatedByID: req.OperatorID}
		if _, err := u.templateRepo.Upsert(txCtx, template); err != nil {
			return err
		}
		_, err = u.versionRepo.Create(txCtx, &model.NotificationTencentSMSTemplateVersion{RuleID: rule.ID, Version: version, SMSSDKAppID: template.SMSSDKAppID, SignName: template.SignName, ProviderTemplateID: template.ProviderTemplateID, ParamTemplates: template.ParamTemplates, CreatedByID: req.OperatorID, UpdatedByID: req.OperatorID})
		return err
	})
	return version, err
}

type PageTencentSMSTemplateVersionsReq struct {
	RuleID int64
	Page   *commonmodel.PageReq
}
type PageTencentSMSTemplateVersionsResp struct {
	Rows []*model.NotificationTencentSMSTemplateVersion
	Page *commonmodel.PageResp
}

func (u *TencentSMSTemplateUsecase) PageVersions(ctx context.Context, req *PageTencentSMSTemplateVersionsReq) (*PageTencentSMSTemplateVersionsResp, error) {
	rule, err := u.ruleRepo.Get(ctx, &repository.NotificationRuleReq{ID: &req.RuleID})
	if err != nil {
		return nil, err
	}
	if rule == nil || rule.Channel != notifyenum.NotificationChannelTencentSMS {
		return nil, fmt.Errorf("notification rule %d is not a Tencent SMS template", req.RuleID)
	}
	page, err := u.versionRepo.Page(ctx, &repository.NotificationTencentSMSTemplateVersionReq{RuleID: rule.ID}, req.Page)
	if err != nil {
		return nil, err
	}
	return &PageTencentSMSTemplateVersionsResp{Rows: page.Rows, Page: page.Page}, nil
}
