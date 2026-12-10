# Permission

Permission 表示管理端 UI 权限节点。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **string** | 权限 ID。 | [optional] [default to undefined]
**realm** | **string** | 登录域。 | [optional] [default to undefined]
**description** | **string** | 管理员可读说明。 | [optional] [default to undefined]
**type** | **string** | 节点类型，取值为 root_menu、menu 或 button。 | [optional] [default to undefined]
**parent_id** | **string** | 父节点 ID；根菜单不设置。 | [optional] [default to undefined]
**route** | **string** | realm 内唯一的前端路由或按钮权限标识。 | [optional] [default to undefined]
**icon** | **string** | 前端图标标识。 | [optional] [default to undefined]
**sort** | **number** | 同级排序值。 | [optional] [default to undefined]
**enabled** | **boolean** | 是否启用。 | [optional] [default to undefined]
**api_ids** | **Array&lt;string&gt;** | 关联 API 目录 ID。 | [optional] [default to undefined]
**created_by** | [**AccountReference**](AccountReference.md) | 创建人账号。 | [optional] [default to undefined]
**updated_by** | [**AccountReference**](AccountReference.md) | 最后更新人账号。 | [optional] [default to undefined]
**created_at** | **string** | 创建时间。 | [optional] [default to undefined]
**updated_at** | **string** | 更新时间。 | [optional] [default to undefined]
**children** | [**Array&lt;Permission&gt;**](Permission.md) | 子权限节点，按同级排序值升序排列。 | [optional] [default to undefined]

## Example

```typescript
import { Permission } from '@bass/bff_bbs_admin-sdk-axios';

const instance: Permission = {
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
    created_by,
    updated_by,
    created_at,
    updated_at,
    children,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
