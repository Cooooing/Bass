# UpsertRoleReq

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | Option<**String**> | 角色 ID；零表示新增。 | [optional]
**realm** | Option<**Realm**> | 登录域。 (enum: LOGIN_REALM_UNSPECIFIED, LOGIN_REALM_BBS, LOGIN_REALM_BBS_ADMIN, LOGIN_REALM_GAME_IDLE) | [optional]
**name** | Option<**String**> | 角色名称。 | [optional]
**description** | Option<**String**> | 角色说明。 | [optional]
**enabled** | Option<**bool**> | 是否启用；新增时未设置默认启用，修改时未设置保持现状。 | [optional]

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


