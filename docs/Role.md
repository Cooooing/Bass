# Role

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | Option<**String**> | 角色 ID。 | [optional]
**realm** | Option<**Realm**> | 登录域。 (enum: LOGIN_REALM_UNSPECIFIED, LOGIN_REALM_BBS, LOGIN_REALM_BBS_ADMIN, LOGIN_REALM_GAME_IDLE) | [optional]
**name** | Option<**String**> | 角色名称。 | [optional]
**description** | Option<**String**> | 角色说明。 | [optional]
**enabled** | Option<**bool**> | 是否启用。 | [optional]
**permission_ids** | Option<**Vec<String>**> | 已绑定的 UI 权限 ID。 | [optional]
**created_by** | Option<[**models::AccountReference**](AccountReference.md)> | 创建人账号。 | [optional]
**updated_by** | Option<[**models::AccountReference**](AccountReference.md)> | 最后更新人账号。 | [optional]
**created_at** | Option<**chrono::DateTime<chrono::FixedOffset>**> | 创建时间。 | [optional]
**updated_at** | Option<**chrono::DateTime<chrono::FixedOffset>**> | 更新时间。 | [optional]

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


