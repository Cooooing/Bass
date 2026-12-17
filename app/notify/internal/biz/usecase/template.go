package usecase

import (
	commonmodel "common/pkg/model"
	utilent "common/pkg/util/ent"
	"context"
	"fmt"
	"log/slog"
	"sort"

	contractrepository "notify/internal/biz/contract/repository"

	"notify/internal/biz/model"
	notifyenum "notify/internal/enum"
)

type TemplateUsecase struct {
	log                                        *slog.Logger
	tx                                         utilent.TxFunc
	notificationRuleRepo                       contractrepository.NotificationRuleRepo
	notificationStationTemplateRepo            contractrepository.NotificationStationTemplateRepo
	notificationEmailTemplateRepo              contractrepository.NotificationEmailTemplateRepo
	notificationTencentSMSTemplateRepo         contractrepository.NotificationTencentSMSTemplateRepo
	notificationLarkWebhookTemplateRepo        contractrepository.NotificationLarkWebhookTemplateRepo
	notificationStationTemplateVersionRepo     contractrepository.NotificationStationTemplateVersionRepo
	notificationEmailTemplateVersionRepo       contractrepository.NotificationEmailTemplateVersionRepo
	notificationTencentSMSTemplateVersionRepo  contractrepository.NotificationTencentSMSTemplateVersionRepo
	notificationLarkWebhookTemplateVersionRepo contractrepository.NotificationLarkWebhookTemplateVersionRepo
}

type NotificationTemplateProvider interface {
	Templates() []*model.NotificationTemplateDefinition
}

func NewTemplateUsecase(
	logger *slog.Logger,
	tx utilent.TxFunc,
	notificationRuleRepo contractrepository.NotificationRuleRepo,
	notificationStationTemplateRepo contractrepository.NotificationStationTemplateRepo,
	notificationEmailTemplateRepo contractrepository.NotificationEmailTemplateRepo,
	notificationTencentSMSTemplateRepo contractrepository.NotificationTencentSMSTemplateRepo,
	notificationLarkWebhookTemplateRepo contractrepository.NotificationLarkWebhookTemplateRepo,
	notificationStationTemplateVersionRepo contractrepository.NotificationStationTemplateVersionRepo,
	notificationEmailTemplateVersionRepo contractrepository.NotificationEmailTemplateVersionRepo,
	notificationTencentSMSTemplateVersionRepo contractrepository.NotificationTencentSMSTemplateVersionRepo,
	notificationLarkWebhookTemplateVersionRepo contractrepository.NotificationLarkWebhookTemplateVersionRepo,
) *TemplateUsecase {
	return &TemplateUsecase{
		log:                                        logger,
		tx:                                         tx,
		notificationRuleRepo:                       notificationRuleRepo,
		notificationStationTemplateRepo:            notificationStationTemplateRepo,
		notificationEmailTemplateRepo:              notificationEmailTemplateRepo,
		notificationTencentSMSTemplateRepo:         notificationTencentSMSTemplateRepo,
		notificationLarkWebhookTemplateRepo:        notificationLarkWebhookTemplateRepo,
		notificationStationTemplateVersionRepo:     notificationStationTemplateVersionRepo,
		notificationEmailTemplateVersionRepo:       notificationEmailTemplateVersionRepo,
		notificationTencentSMSTemplateVersionRepo:  notificationTencentSMSTemplateVersionRepo,
		notificationLarkWebhookTemplateVersionRepo: notificationLarkWebhookTemplateVersionRepo,
	}
}

type ListEnabledRulesWithTemplatesReq struct {
	NotificationType notifyenum.NotificationType
	Language         notifyenum.Language
	Channels         []notifyenum.NotificationChannel
}

func (u *TemplateUsecase) ListEnabledRulesWithTemplates(ctx context.Context, req *ListEnabledRulesWithTemplatesReq) ([]*model.NotificationRule, error) {
	if req == nil {
		return nil, nil
	}
	rules, err := u.notificationRuleRepo.List(ctx, &contractrepository.NotificationRuleReq{
		NotificationType: &req.NotificationType,
		Language:         &req.Language,
		Channels:         req.Channels,
		Enabled:          new(true),
	})
	if err != nil || len(rules) == 0 {
		return rules, err
	}
	rulesByID, ruleIDsByChannel := u.indexNotificationRules(rules)
	if err := u.loadStationTemplates(ctx, ruleIDsByChannel[notifyenum.NotificationChannelStation], rulesByID); err != nil {
		return nil, err
	}
	if err := u.loadEmailTemplates(ctx, ruleIDsByChannel[notifyenum.NotificationChannelEmail], rulesByID); err != nil {
		return nil, err
	}
	if err := u.loadTencentSMSTemplates(ctx, ruleIDsByChannel[notifyenum.NotificationChannelTencentSMS], rulesByID); err != nil {
		return nil, err
	}
	if err := u.loadLarkWebhookTemplates(ctx, ruleIDsByChannel[notifyenum.NotificationChannelLarkWebhook], rulesByID); err != nil {
		return nil, err
	}
	return rules, nil
}

func (*TemplateUsecase) indexNotificationRules(rules []*model.NotificationRule) (map[int64]*model.NotificationRule, map[notifyenum.NotificationChannel][]int64) {
	rulesByID := make(map[int64]*model.NotificationRule, len(rules))
	ruleIDsByChannel := make(map[notifyenum.NotificationChannel][]int64)
	for _, rule := range rules {
		if rule == nil || rule.ID == 0 {
			continue
		}
		rulesByID[rule.ID] = rule
		ruleIDsByChannel[rule.Channel] = append(ruleIDsByChannel[rule.Channel], rule.ID)
	}
	return rulesByID, ruleIDsByChannel
}

func (u *TemplateUsecase) loadStationTemplates(ctx context.Context, ruleIDs []int64, rulesByID map[int64]*model.NotificationRule) error {
	if len(ruleIDs) == 0 {
		return nil
	}
	templates, err := u.notificationStationTemplateRepo.List(ctx, &contractrepository.NotificationStationTemplateReq{RuleIDs: ruleIDs})
	if err != nil {
		return err
	}
	for _, item := range templates {
		if item != nil && rulesByID[item.RuleID] != nil {
			rulesByID[item.RuleID].StationTemplate = item
		}
	}
	return nil
}

func (u *TemplateUsecase) loadEmailTemplates(ctx context.Context, ruleIDs []int64, rulesByID map[int64]*model.NotificationRule) error {
	if len(ruleIDs) == 0 {
		return nil
	}
	templates, err := u.notificationEmailTemplateRepo.List(ctx, &contractrepository.NotificationEmailTemplateReq{RuleIDs: ruleIDs})
	if err != nil {
		return err
	}
	for _, item := range templates {
		if item != nil && rulesByID[item.RuleID] != nil {
			rulesByID[item.RuleID].EmailTemplate = item
		}
	}
	return nil
}

func (u *TemplateUsecase) loadTencentSMSTemplates(ctx context.Context, ruleIDs []int64, rulesByID map[int64]*model.NotificationRule) error {
	if len(ruleIDs) == 0 {
		return nil
	}
	templates, err := u.notificationTencentSMSTemplateRepo.List(ctx, &contractrepository.NotificationTencentSMSTemplateReq{RuleIDs: ruleIDs})
	if err != nil {
		return err
	}
	for _, item := range templates {
		if item != nil && rulesByID[item.RuleID] != nil {
			rulesByID[item.RuleID].TencentSMSTemplate = item
		}
	}
	return nil
}

func (u *TemplateUsecase) loadLarkWebhookTemplates(ctx context.Context, ruleIDs []int64, rulesByID map[int64]*model.NotificationRule) error {
	if len(ruleIDs) == 0 {
		return nil
	}
	templates, err := u.notificationLarkWebhookTemplateRepo.List(ctx, &contractrepository.NotificationLarkWebhookTemplateReq{RuleIDs: ruleIDs})
	if err != nil {
		return err
	}
	for _, item := range templates {
		if item != nil && rulesByID[item.RuleID] != nil {
			rulesByID[item.RuleID].LarkWebhookTemplate = item
		}
	}
	return nil
}

func (u *TemplateUsecase) InitDefaultTemplates(ctx context.Context, handlers []NotificationTemplateProvider) error {
	if u == nil || u.notificationRuleRepo == nil {
		return nil
	}
	definitions := u.collectDefaultTemplateDefinitions(handlers)
	if len(definitions.templates) > 0 {
		sort.Strings(definitions.keys)
		if err := u.saveDefaultTemplateDefinitions(ctx, definitions); err != nil {
			return err
		}
	}
	if err := u.ensureTemplateVersions(ctx); err != nil {
		return err
	}
	if u.log != nil {
		u.log.Info("notification templates initialized", slog.Int("count", len(definitions.templates)))
	}
	return nil
}

type defaultTemplateDefinitions struct {
	templates         map[string]*model.NotificationTemplateDefinition
	keys              []string
	rules             []*model.NotificationRule
	notificationTypes []notifyenum.NotificationType
	channels          []notifyenum.NotificationChannel
	languages         []notifyenum.Language
}

func (*TemplateUsecase) collectDefaultTemplateDefinitions(handlers []NotificationTemplateProvider) *defaultTemplateDefinitions {
	definitions := &defaultTemplateDefinitions{templates: make(map[string]*model.NotificationTemplateDefinition)}
	for _, handler := range handlers {
		if handler == nil {
			continue
		}
		for _, template := range handler.Templates() {
			definitions.add(template)
		}
	}
	return definitions
}

func (d *defaultTemplateDefinitions) add(template *model.NotificationTemplateDefinition) {
	if template == nil {
		return
	}
	key := fmt.Sprintf("%s:%s:%s", template.NotificationType, template.Channel, template.Language)
	if _, exists := d.templates[key]; exists {
		return
	}
	d.templates[key] = template
	d.keys = append(d.keys, key)
	d.rules = append(d.rules, &model.NotificationRule{
		NotificationType: template.NotificationType,
		Channel:          template.Channel,
		Language:         template.Language,
		Enabled:          template.Enabled,
	})
	d.notificationTypes = append(d.notificationTypes, template.NotificationType)
	d.channels = append(d.channels, template.Channel)
	d.languages = append(d.languages, template.Language)
}

func (u *TemplateUsecase) saveDefaultTemplateDefinitions(ctx context.Context, definitions *defaultTemplateDefinitions) error {
	return u.tx(ctx, func(txCtx context.Context) error {
		if err := u.notificationRuleRepo.BulkCreateIfAbsent(txCtx, definitions.rules); err != nil {
			return err
		}
		rules, err := u.notificationRuleRepo.List(txCtx, &contractrepository.NotificationRuleReq{
			NotificationTypes: definitions.notificationTypes,
			Channels:          definitions.channels,
			Languages:         definitions.languages,
		})
		if err != nil {
			return err
		}
		batches, err := definitions.buildTemplateBatches(rules)
		if err != nil {
			return err
		}
		return u.bulkUpsertTemplateBatches(txCtx, batches)
	})
}

type notificationTemplateBatches struct {
	station     []*model.NotificationStationTemplate
	email       []*model.NotificationEmailTemplate
	tencentSMS  []*model.NotificationTencentSMSTemplate
	larkWebhook []*model.NotificationLarkWebhookTemplate
}

func (d *defaultTemplateDefinitions) buildTemplateBatches(rules []*model.NotificationRule) (*notificationTemplateBatches, error) {
	rulesByKey := make(map[string]*model.NotificationRule, len(rules))
	for _, rule := range rules {
		if rule != nil {
			rulesByKey[fmt.Sprintf("%s:%s:%s", rule.NotificationType, rule.Channel, rule.Language)] = rule
		}
	}
	batches := &notificationTemplateBatches{}
	for _, key := range d.keys {
		if err := batches.add(d.templates[key], rulesByKey[key]); err != nil {
			return nil, err
		}
	}
	return batches, nil
}

func (b *notificationTemplateBatches) add(template *model.NotificationTemplateDefinition, rule *model.NotificationRule) error {
	if rule == nil || rule.ID == 0 {
		return fmt.Errorf("notification rule not saved: notification_type=%s channel=%s language=%s", template.NotificationType, template.Channel, template.Language)
	}
	switch template.Channel {
	case notifyenum.NotificationChannelStation:
		if template.StationTemplate == nil {
			return fmt.Errorf("station template is required: rule_id=%d", rule.ID)
		}
		b.station = append(b.station, &model.NotificationStationTemplate{RuleID: rule.ID, TitleTemplate: template.StationTemplate.TitleTemplate, ContentTemplate: template.StationTemplate.ContentTemplate})
	case notifyenum.NotificationChannelEmail:
		if template.EmailTemplate == nil {
			return fmt.Errorf("email template is required: rule_id=%d", rule.ID)
		}
		b.email = append(b.email, &model.NotificationEmailTemplate{RuleID: rule.ID, SubjectTemplate: template.EmailTemplate.SubjectTemplate, BodyTemplate: template.EmailTemplate.BodyTemplate, ContentType: template.EmailTemplate.ContentType})
	case notifyenum.NotificationChannelTencentSMS:
		if template.TencentSMSTemplate == nil {
			return fmt.Errorf("tencent sms template is required: rule_id=%d", rule.ID)
		}
		b.tencentSMS = append(b.tencentSMS, &model.NotificationTencentSMSTemplate{RuleID: rule.ID, SMSSDKAppID: template.TencentSMSTemplate.SMSSDKAppID, SignName: template.TencentSMSTemplate.SignName, ProviderTemplateID: template.TencentSMSTemplate.ProviderTemplateID, ParamTemplates: template.TencentSMSTemplate.ParamTemplates})
	case notifyenum.NotificationChannelLarkWebhook:
		if template.LarkWebhookTemplate == nil {
			return fmt.Errorf("lark webhook template is required: rule_id=%d", rule.ID)
		}
		b.larkWebhook = append(b.larkWebhook, &model.NotificationLarkWebhookTemplate{RuleID: rule.ID, WebhookID: template.LarkWebhookTemplate.WebhookID, Token: template.LarkWebhookTemplate.Token, Secret: template.LarkWebhookTemplate.Secret, MsgType: template.LarkWebhookTemplate.MsgType, ContentTemplate: template.LarkWebhookTemplate.ContentTemplate})
	default:
		return fmt.Errorf("unsupported notification channel: %s", template.Channel)
	}
	return nil
}

func (u *TemplateUsecase) bulkUpsertTemplateBatches(ctx context.Context, batches *notificationTemplateBatches) error {
	if err := u.notificationStationTemplateRepo.BulkCreateIfAbsent(ctx, batches.station); err != nil {
		return err
	}
	if err := u.notificationEmailTemplateRepo.BulkCreateIfAbsent(ctx, batches.email); err != nil {
		return err
	}
	if err := u.notificationTencentSMSTemplateRepo.BulkCreateIfAbsent(ctx, batches.tencentSMS); err != nil {
		return err
	}
	return u.notificationLarkWebhookTemplateRepo.BulkCreateIfAbsent(ctx, batches.larkWebhook)
}

type UpdateNotificationRuleReq struct {
	ID         int64
	Enabled    bool
	OperatorID int64
}

type PageNotificationRulesReq struct {
	NotificationType *notifyenum.NotificationType
	Channel          *notifyenum.NotificationChannel
	Language         *notifyenum.Language
	Enabled          *bool
	Page             *commonmodel.PageReq
}

type PageNotificationRulesResp struct {
	Rows []*model.NotificationRule
	Page *commonmodel.PageResp
}

func (u *TemplateUsecase) PageRules(ctx context.Context, req *PageNotificationRulesReq) (*PageNotificationRulesResp, error) {
	page, err := u.notificationRuleRepo.Page(ctx, &contractrepository.NotificationRuleReq{
		NotificationType: req.NotificationType,
		Channel:          req.Channel,
		Language:         req.Language,
		Enabled:          req.Enabled,
	}, req.Page)
	if err != nil {
		return nil, err
	}
	return &PageNotificationRulesResp{Rows: page.Rows, Page: page.Page}, nil
}

func (u *TemplateUsecase) UpdateRule(ctx context.Context, req *UpdateNotificationRuleReq) error {
	rule, err := u.notificationRuleRepo.Get(ctx, &contractrepository.NotificationRuleReq{ID: &req.ID})
	if err != nil || rule == nil {
		return err
	}
	rule.Enabled = req.Enabled
	rule.UpdatedByID = req.OperatorID
	_, err = u.notificationRuleRepo.Upsert(ctx, rule)
	return err
}

func (u *TemplateUsecase) ensureTemplateVersions(ctx context.Context) error {
	rules, err := u.notificationRuleRepo.List(ctx, nil)
	if err != nil {
		return err
	}
	for _, rule := range rules {
		exists, err := u.hasTemplateVersion(ctx, rule)
		if err != nil {
			return err
		}
		if exists {
			continue
		}
		if err := u.createInitialTemplateVersion(ctx, rule); err != nil {
			return err
		}
	}
	return nil
}

func (u *TemplateUsecase) createInitialTemplateVersion(ctx context.Context, rule *model.NotificationRule) error {
	operatorID := rule.UpdatedByID
	switch rule.Channel {
	case notifyenum.NotificationChannelStation:
		template, err := u.notificationStationTemplateRepo.Get(ctx, &contractrepository.NotificationStationTemplateReq{RuleID: &rule.ID})
		if err != nil {
			return err
		}
		if template == nil {
			return fmt.Errorf("station template for rule %d was not found", rule.ID)
		}
		return u.notificationStationTemplateVersionRepo.CreateIfAbsent(ctx, &model.NotificationStationTemplateVersion{
			RuleID: rule.ID, Version: 1, TitleTemplate: template.TitleTemplate, ContentTemplate: template.ContentTemplate,
			CreatedByID: operatorID, UpdatedByID: operatorID,
		})
	case notifyenum.NotificationChannelEmail:
		template, err := u.notificationEmailTemplateRepo.Get(ctx, &contractrepository.NotificationEmailTemplateReq{RuleID: &rule.ID})
		if err != nil {
			return err
		}
		if template == nil {
			return fmt.Errorf("email template for rule %d was not found", rule.ID)
		}
		return u.notificationEmailTemplateVersionRepo.CreateIfAbsent(ctx, &model.NotificationEmailTemplateVersion{
			RuleID: rule.ID, Version: 1, SubjectTemplate: template.SubjectTemplate, BodyTemplate: template.BodyTemplate,
			ContentType: template.ContentType, CreatedByID: operatorID, UpdatedByID: operatorID,
		})
	case notifyenum.NotificationChannelTencentSMS:
		template, err := u.notificationTencentSMSTemplateRepo.Get(ctx, &contractrepository.NotificationTencentSMSTemplateReq{RuleID: &rule.ID})
		if err != nil {
			return err
		}
		if template == nil {
			return fmt.Errorf("tencent SMS template for rule %d was not found", rule.ID)
		}
		return u.notificationTencentSMSTemplateVersionRepo.CreateIfAbsent(ctx, &model.NotificationTencentSMSTemplateVersion{
			RuleID: rule.ID, Version: 1, SMSSDKAppID: template.SMSSDKAppID, SignName: template.SignName,
			ProviderTemplateID: template.ProviderTemplateID, ParamTemplates: template.ParamTemplates,
			CreatedByID: operatorID, UpdatedByID: operatorID,
		})
	case notifyenum.NotificationChannelLarkWebhook:
		template, err := u.notificationLarkWebhookTemplateRepo.Get(ctx, &contractrepository.NotificationLarkWebhookTemplateReq{RuleID: &rule.ID})
		if err != nil {
			return err
		}
		if template == nil {
			return fmt.Errorf("lark webhook template for rule %d was not found", rule.ID)
		}
		return u.notificationLarkWebhookTemplateVersionRepo.CreateIfAbsent(ctx, &model.NotificationLarkWebhookTemplateVersion{
			RuleID: rule.ID, Version: 1, WebhookID: template.WebhookID, Token: template.Token, Secret: template.Secret,
			MsgType: template.MsgType, ContentTemplate: template.ContentTemplate,
			CreatedByID: operatorID, UpdatedByID: operatorID,
		})
	default:
		return fmt.Errorf("unsupported notification template channel: %s", rule.Channel)
	}
}

func (u *TemplateUsecase) hasTemplateVersion(ctx context.Context, rule *model.NotificationRule) (bool, error) {
	switch rule.Channel {
	case notifyenum.NotificationChannelStation:
		row, err := u.notificationStationTemplateVersionRepo.Get(ctx, &contractrepository.NotificationStationTemplateVersionReq{RuleID: rule.ID})
		return row != nil, err
	case notifyenum.NotificationChannelEmail:
		row, err := u.notificationEmailTemplateVersionRepo.Get(ctx, &contractrepository.NotificationEmailTemplateVersionReq{RuleID: rule.ID})
		return row != nil, err
	case notifyenum.NotificationChannelTencentSMS:
		row, err := u.notificationTencentSMSTemplateVersionRepo.Get(ctx, &contractrepository.NotificationTencentSMSTemplateVersionReq{RuleID: rule.ID})
		return row != nil, err
	case notifyenum.NotificationChannelLarkWebhook:
		row, err := u.notificationLarkWebhookTemplateVersionRepo.Get(ctx, &contractrepository.NotificationLarkWebhookTemplateVersionReq{RuleID: rule.ID})
		return row != nil, err
	default:
		return false, fmt.Errorf("unsupported notification template channel: %s", rule.Channel)
	}
}
