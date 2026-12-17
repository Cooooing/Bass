

# NotificationEmailAnnouncementRow

NotificationEmailAnnouncementRow 表示邮件公告批次及其审计信息。

## Properties

| Name | Type | Description | Notes |
|------------ | ------------- | ------------- | -------------|
|**id** | **String** | 公告 ID。 |  [optional] |
|**isGlobal** | **Boolean** | 是否面向所有正常账号。 |  [optional] |
|**userIds** | **List&lt;String&gt;** | 定向收件人用户 ID。 |  [optional] |
|**subject** | **String** | 邮件主题。 |  [optional] |
|**htmlBody** | **String** | HTML 正文。 |  [optional] |
|**scheduledAt** | **OffsetDateTime** | 计划发送时间。 |  [optional] |
|**createdById** | **String** | 创建人用户 ID。 |  [optional] |
|**createdByName** | **String** | 创建人用户名。 |  [optional] |
|**createdAt** | **OffsetDateTime** | 创建时间。 |  [optional] |
|**recipients** | [**List&lt;NotificationEmailAnnouncementRecipient&gt;**](NotificationEmailAnnouncementRecipient.md) | 定向收件人详情。 |  [optional] |



