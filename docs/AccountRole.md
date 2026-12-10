# AccountRole

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**role** | Option<[**models::Role**](Role.md)> | 角色。 | [optional]
**granted_by** | Option<[**models::AccountReference**](AccountReference.md)> | 授权人账号。 | [optional]
**expires_at** | Option<**chrono::DateTime<chrono::FixedOffset>**> | 授权过期时间；未设置表示永久。 | [optional]
**created_at** | Option<**chrono::DateTime<chrono::FixedOffset>**> | 授权时间。 | [optional]
**updated_at** | Option<**chrono::DateTime<chrono::FixedOffset>**> | 最后更新时间。 | [optional]

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


