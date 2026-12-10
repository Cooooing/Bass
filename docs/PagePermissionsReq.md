# PagePermissionsReq

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**page** | Option<[**models::PageReq**](PageReq.md)> | 分页参数。 | [optional]
**realm** | Option<**Realm**> | 登录域。 (enum: LOGIN_REALM_UNSPECIFIED, LOGIN_REALM_BBS, LOGIN_REALM_BBS_ADMIN, LOGIN_REALM_GAME_IDLE) | [optional]
**route** | Option<**String**> | 路由模糊查询文本；按忽略大小写的包含关系匹配，命中子节点时保留其祖先。 | [optional]
**r#type** | Option<**String**> | 节点类型；未设置时不过滤。 | [optional]
**enabled** | Option<**bool**> | 是否启用；未设置时不过滤。 | [optional]

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


