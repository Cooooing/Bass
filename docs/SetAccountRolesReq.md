# SetAccountRolesReq

保存请求。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**user_id** | **string** | 被授权账号 ID。 | [optional] [default to undefined]
**realm** | **string** | 登录域。 | [optional] [default to undefined]
**assignments** | [**Array&lt;AccountRoleAssignment&gt;**](AccountRoleAssignment.md) | 指定登录域内完整角色授权集合。 | [optional] [default to undefined]

## Example

```typescript
import { SetAccountRolesReq } from '@bass/bff_bbs_admin-sdk-axios';

const instance: SetAccountRolesReq = {
    user_id,
    realm,
    assignments,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
