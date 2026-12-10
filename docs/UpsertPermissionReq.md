# UpsertPermissionReq

保存请求。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **string** | 权限 ID；零表示新增。 | [optional] [default to undefined]
**realm** | **string** | 登录域。 | [optional] [default to undefined]
**description** | **string** | 管理员可读说明。 | [optional] [default to undefined]
**type** | **string** | 节点类型，取值为 root_menu、menu 或 button。 | [optional] [default to undefined]
**parent_id** | **string** | 父节点 ID；根菜单不设置。 | [optional] [default to undefined]
**route** | **string** | realm 内唯一的前端路由或按钮权限标识。 | [optional] [default to undefined]
**icon** | **string** | 前端图标标识。 | [optional] [default to undefined]
**sort** | **number** | 同级排序值。 | [optional] [default to undefined]
**enabled** | **boolean** | 是否启用；新增时未设置默认启用，修改时未设置保持现状。 | [optional] [default to undefined]
**api_ids** | **Array&lt;string&gt;** | 关联 API 目录 ID。 | [optional] [default to undefined]

## Example

```typescript
import { UpsertPermissionReq } from '@bass/bff_bbs_admin-sdk-axios';

const instance: UpsertPermissionReq = {
    id,
    realm,
    description,
    type,
    parent_id,
    route,
    icon,
    sort,
    enabled,
    api_ids,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
