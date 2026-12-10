# CompletePasswordResetReq

完成密码Reset 的请求参数。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**email** | **string** | 已绑定邮箱 | [optional] [default to undefined]
**phone** | **string** | 已绑定手机号 | [optional] [default to undefined]
**code** | **string** | 找回验证码 | [default to undefined]
**new_password** | **string** | 新密码 | [default to undefined]
**totp_code** | **string** | 已启用 TOTP 时必须提供的验证码 | [optional] [default to undefined]

## Example

```typescript
import { CompletePasswordResetReq } from '@bass/bff_bbs-sdk-axios';

const instance: CompletePasswordResetReq = {
    email,
    phone,
    code,
    new_password,
    totp_code,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
