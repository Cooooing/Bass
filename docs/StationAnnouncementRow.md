# StationAnnouncementRow

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | Option<**String**> | 公告 ID。 | [optional]
**is_global** | Option<**bool**> | 是否面向所有正常账号。 | [optional]
**user_ids** | Option<**Vec<String>**> | 定向公告用户 ID。 | [optional]
**title** | Option<**String**> | 公告标题。 | [optional]
**content** | Option<**String**> | 公告 Markdown 正文。 | [optional]
**scheduled_at** | Option<**chrono::DateTime<chrono::FixedOffset>**> | 计划发送时间。 | [optional]
**created_by_id** | Option<**String**> | 创建人用户 ID。 | [optional]
**created_by_name** | Option<**String**> | 创建人用户名。 | [optional]
**created_at** | Option<**chrono::DateTime<chrono::FixedOffset>**> | 创建时间。 | [optional]
**recipients** | Option<[**Vec<models::StationAnnouncementRecipient>**](StationAnnouncementRecipient.md)> | 定向公告收件人详情。 | [optional]

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


