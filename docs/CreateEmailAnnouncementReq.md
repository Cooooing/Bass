# CreateEmailAnnouncementReq

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**is_global** | Option<**bool**> | 是否发送给所有正常账号。 | [optional]
**user_ids** | Option<**Vec<String>**> | 定向收件人用户 ID。 | [optional]
**subject** | Option<**String**> | 邮件主题。 | [optional]
**html_body** | Option<**String**> | HTML 正文。 | [optional]
**scheduled_at** | Option<**chrono::DateTime<chrono::FixedOffset>**> | 计划发送时间；未设置时立即发送。 | [optional]

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


