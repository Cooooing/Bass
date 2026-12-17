

# StationAnnouncementRow

StationAnnouncementRow 表示公告批次及其审计信息。

## Properties

| Name | Type | Description | Notes |
|------------ | ------------- | ------------- | -------------|
|**id** | **String** | 公告 ID。 |  [optional] |
|**isGlobal** | **Boolean** | 是否面向所有正常账号。 |  [optional] |
|**userIds** | **List&lt;String&gt;** | 定向公告用户 ID。 |  [optional] |
|**title** | **String** | 公告标题。 |  [optional] |
|**content** | **String** | 公告 Markdown 正文。 |  [optional] |
|**scheduledAt** | **OffsetDateTime** | 计划发送时间。 |  [optional] |
|**createdById** | **String** | 创建人用户 ID。 |  [optional] |
|**createdByName** | **String** | 创建人用户名。 |  [optional] |
|**createdAt** | **OffsetDateTime** | 创建时间。 |  [optional] |
|**recipients** | [**List&lt;StationAnnouncementRecipient&gt;**](StationAnnouncementRecipient.md) | 定向公告收件人详情。 |  [optional] |



