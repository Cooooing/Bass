package model

type NotificationStationTemplateRow struct {
	Rule     *NotificationRule
	Template *NotificationStationTemplate
	Version  int64
}
