package model

type NotificationEmailTemplateRow struct {
	Rule     *NotificationRule
	Template *NotificationEmailTemplate
	Version  int64
}
