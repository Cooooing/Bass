# NotificationEmailAnnouncementRow

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | Option<**String**> | 公告 ID。 | [optional]
**is_global** | Option<**bool**> | 是否面向所有正常账号。 | [optional]
**user_ids** | Option<**Vec<String>**> | 定向收件人用户 ID。 | [optional]
**subject** | Option<**String**> | 邮件主题。 | [optional]
**html_body** | Option<**String**> | HTML 正文。 | [optional]
**scheduled_at** | Option<**chrono::DateTime<chrono::FixedOffset>**> | 计划发送时间。 | [optional]
**created_by_id** | Option<**String**> | 创建人用户 ID。 | [optional]
**created_by_name** | Option<**String**> | 创建人用户名。 | [optional]
**created_at** | Option<**chrono::DateTime<chrono::FixedOffset>**> | 创建时间。 | [optional]
**recipients** | Option<[**Vec<models::NotificationEmailAnnouncementRecipient>**](NotificationEmailAnnouncementRecipient.md)> | 定向收件人详情。 | [optional]

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


