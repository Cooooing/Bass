# SendEmailOtpReq

发送邮箱Otp 的请求参数。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**email** | **string** | 邮箱地址 | [default to undefined]
**purpose** | **string** | 验证码用途。 | [default to undefined]

## Example

```typescript
import { SendEmailOtpReq } from '@bass/bff_bbs-sdk-axios';

const instance: SendEmailOtpReq = {
    email,
    purpose,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
