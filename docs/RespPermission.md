# RespPermission

管理端 UI 权限节点。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **string** | 权限 ID。 | [optional] [default to undefined]
**type** | **string** | 节点类型，取值为 root_menu、menu 或 button。 | [optional] [default to undefined]
**parent_id** | **string** | 父节点 ID；根菜单不设置。 | [optional] [default to undefined]
**route** | **string** | 前端路由或按钮权限标识。 | [optional] [default to undefined]
**icon** | **string** | 前端图标标识。 | [optional] [default to undefined]
**sort** | **number** | 同级排序值。 | [optional] [default to undefined]

## Example

```typescript
import { RespPermission } from '@bass/bff_bbs_admin-sdk-axios';

const instance: RespPermission = {
    id,
    type,
    parent_id,
    route,
    icon,
    sort,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
