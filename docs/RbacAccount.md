# RbacAccount

RbacAccount 表示后台账号目录项。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **string** | 账号 ID。 | [optional] [default to undefined]
**name** | **string** | 账号名。 | [optional] [default to undefined]
**nickname** | **string** | 昵称。 | [optional] [default to undefined]
**email** | **string** | 邮箱地址。 | [optional] [default to undefined]
**phone** | **string** | 手机号。 | [optional] [default to undefined]
**avatar_asset_id** | **string** | 头像资源 ID。 | [optional] [default to undefined]
**status** | **string** | 账号状态。 | [optional] [default to undefined]
**created_at** | **string** | 创建时间。 | [optional] [default to undefined]

## Example

```typescript
import { RbacAccount } from '@bass/bff_bbs_admin-sdk-axios';

const instance: RbacAccount = {
    id,
    name,
    nickname,
    email,
    phone,
    avatar_asset_id,
    status,
    created_at,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
