# AccountRoleAssignment

AccountRoleAssignment 表示一次账号角色授权配置。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**role_id** | **string** | 角色 ID。 | [optional] [default to undefined]
**expires_at** | **string** | 授权过期时间；未设置表示永久。 | [optional] [default to undefined]

## Example

```typescript
import { AccountRoleAssignment } from '@bass/bff_bbs_admin-sdk-axios';

const instance: AccountRoleAssignment = {
    role_id,
    expires_at,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
