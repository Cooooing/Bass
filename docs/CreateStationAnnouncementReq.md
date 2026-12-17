

# CreateStationAnnouncementReq

创建请求。

## Properties

| Name | Type | Description | Notes |
|------------ | ------------- | ------------- | -------------|
|**isGlobal** | **Boolean** | 是否发送给所有正常账号。 |  [optional] |
|**userIds** | **List&lt;String&gt;** | 定向收件人用户 ID。 |  [optional] |
|**title** | **String** | 公告标题。 |  [optional] |
|**content** | **String** | 公告 Markdown 正文。 |  [optional] |
|**scheduledAt** | **OffsetDateTime** | 计划发送时间；未设置时立即发送。 |  [optional] |



