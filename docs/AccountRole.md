# AccountRole

AccountRole 表示账号当前拥有的角色授权。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**role** | [**Role**](Role.md) | 角色。 | [optional] [default to undefined]
**granted_by** | [**AccountReference**](AccountReference.md) | 授权人账号。 | [optional] [default to undefined]
**expires_at** | **string** | 授权过期时间；未设置表示永久。 | [optional] [default to undefined]
**created_at** | **string** | 授权时间。 | [optional] [default to undefined]
**updated_at** | **string** | 最后更新时间。 | [optional] [default to undefined]

## Example

```typescript
import { AccountRole } from '@bass/bff_bbs_admin-sdk-axios';

const instance: AccountRole = {
    role,
    granted_by,
    expires_at,
    created_at,
    updated_at,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
