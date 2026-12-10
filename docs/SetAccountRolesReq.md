# SetAccountRolesReq

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**user_id** | Option<**String**> | 被授权账号 ID。 | [optional]
**realm** | Option<**Realm**> | 登录域。 (enum: LOGIN_REALM_UNSPECIFIED, LOGIN_REALM_BBS, LOGIN_REALM_BBS_ADMIN, LOGIN_REALM_GAME_IDLE) | [optional]
**assignments** | Option<[**Vec<models::AccountRoleAssignment>**](AccountRoleAssignment.md)> | 指定登录域内完整角色授权集合。 | [optional]

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


