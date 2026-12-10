# SetRolePermissionsReq

替换请求。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**role_id** | **string** | 角色 ID。 | [optional] [default to undefined]
**realm** | **string** | 登录域。 | [optional] [default to undefined]
**permission_ids** | **Array&lt;string&gt;** | 完整权限 ID 集合。 | [optional] [default to undefined]

## Example

```typescript
import { SetRolePermissionsReq } from '@bass/bff_bbs_admin-sdk-axios';

const instance: SetRolePermissionsReq = {
    role_id,
    realm,
    permission_ids,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
