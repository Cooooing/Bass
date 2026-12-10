# UpsertRoleReq

保存请求。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **string** | 角色 ID；零表示新增。 | [optional] [default to undefined]
**realm** | **string** | 登录域。 | [optional] [default to undefined]
**name** | **string** | 角色名称。 | [optional] [default to undefined]
**description** | **string** | 角色说明。 | [optional] [default to undefined]
**enabled** | **boolean** | 是否启用；新增时未设置默认启用，修改时未设置保持现状。 | [optional] [default to undefined]

## Example

```typescript
import { UpsertRoleReq } from '@bass/bff_bbs_admin-sdk-axios';

const instance: UpsertRoleReq = {
    id,
    realm,
    name,
    description,
    enabled,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
