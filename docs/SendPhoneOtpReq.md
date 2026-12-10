# SendPhoneOtpReq

发送PhoneOtp 的请求参数。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**phone** | **string** | 手机号 | [default to undefined]
**purpose** | **string** | 验证码用途。 | [default to undefined]

## Example

```typescript
import { SendPhoneOtpReq } from '@bass/bff_bbs-sdk-axios';

const instance: SendPhoneOtpReq = {
    phone,
    purpose,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
