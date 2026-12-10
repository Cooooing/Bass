# UpdatePasswordAccountReq

更新密码账号 的请求参数。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**old_password** | **string** | 旧密码，必填 | [default to undefined]
**new_password** | **string** | 新密码，必填 | [default to undefined]

## Example

```typescript
import { UpdatePasswordAccountReq } from '@bass/bff_bbs-sdk-axios';

const instance: UpdatePasswordAccountReq = {
    old_password,
    new_password,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
