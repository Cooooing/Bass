# Role

Role 表示管理端角色。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **string** | 角色 ID。 | [optional] [default to undefined]
**realm** | **string** | 登录域。 | [optional] [default to undefined]
**name** | **string** | 角色名称。 | [optional] [default to undefined]
**description** | **string** | 角色说明。 | [optional] [default to undefined]
**enabled** | **boolean** | 是否启用。 | [optional] [default to undefined]
**permission_ids** | **Array&lt;string&gt;** | 已绑定的 UI 权限 ID。 | [optional] [default to undefined]
**created_by** | [**AccountReference**](AccountReference.md) | 创建人账号。 | [optional] [default to undefined]
**updated_by** | [**AccountReference**](AccountReference.md) | 最后更新人账号。 | [optional] [default to undefined]
**created_at** | **string** | 创建时间。 | [optional] [default to undefined]
**updated_at** | **string** | 更新时间。 | [optional] [default to undefined]

## Example

```typescript
import { Role } from '@bass/bff_bbs_admin-sdk-axios';

const instance: Role = {
    id,
    realm,
    name,
    description,
    enabled,
    permission_ids,
    created_by,
    updated_by,
    created_at,
    updated_at,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
