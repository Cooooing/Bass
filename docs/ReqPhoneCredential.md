# ReqPhoneCredential

登录 操作使用的 PhoneCredential 数据。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**phone** | **string** | 手机号 | [optional] [default to undefined]
**code** | **string** | 手机 OTP | [optional] [default to undefined]

## Example

```typescript
import { ReqPhoneCredential } from '@bass/bff_bbs-sdk-axios';

const instance: ReqPhoneCredential = {
    phone,
    code,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
