# Permission

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | Option<**String**> | 权限 ID。 | [optional]
**realm** | Option<**Realm**> | 登录域。 (enum: LOGIN_REALM_UNSPECIFIED, LOGIN_REALM_BBS, LOGIN_REALM_BBS_ADMIN, LOGIN_REALM_GAME_IDLE) | [optional]
**description** | Option<**String**> | 管理员可读说明。 | [optional]
**r#type** | Option<**String**> | 节点类型，取值为 root_menu、menu 或 button。 | [optional]
**parent_id** | Option<**String**> | 父节点 ID；根菜单不设置。 | [optional]
**route** | Option<**String**> | realm 内唯一的前端路由或按钮权限标识。 | [optional]
**icon** | Option<**String**> | 前端图标标识。 | [optional]
**sort** | Option<**i32**> | 同级排序值。 | [optional]
**enabled** | Option<**bool**> | 是否启用。 | [optional]
**api_ids** | Option<**Vec<String>**> | 关联 API 目录 ID。 | [optional]
**created_by** | Option<[**models::AccountReference**](AccountReference.md)> | 创建人账号。 | [optional]
**updated_by** | Option<[**models::AccountReference**](AccountReference.md)> | 最后更新人账号。 | [optional]
**created_at** | Option<**chrono::DateTime<chrono::FixedOffset>**> | 创建时间。 | [optional]
**updated_at** | Option<**chrono::DateTime<chrono::FixedOffset>**> | 更新时间。 | [optional]
**children** | Option<[**Vec<models::Permission>**](Permission.md)> | 子权限节点，按同级排序值升序排列。 | [optional]

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


