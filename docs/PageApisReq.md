# PageApisReq

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**page** | Option<[**models::PageReq**](PageReq.md)> | 分页参数。 | [optional]
**realm** | Option<**Realm**> | 登录域。 (enum: LOGIN_REALM_UNSPECIFIED, LOGIN_REALM_BBS, LOGIN_REALM_BBS_ADMIN, LOGIN_REALM_GAME_IDLE) | [optional]
**name** | Option<**String**> | API 名称；未设置时不过滤。 | [optional]
**operation_code** | Option<**String**> | operation 编码；未设置时不过滤。 | [optional]
**authorization_required** | Option<**bool**> | 是否需要角色权限；未设置时不过滤。 | [optional]
**active** | Option<**bool**> | 是否启用；未设置时不过滤。 | [optional]

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


