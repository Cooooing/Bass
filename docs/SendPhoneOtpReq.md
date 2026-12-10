

# SendPhoneOtpReq

发送PhoneOtp 的请求参数。

## Properties

| Name | Type | Description | Notes |
|------------ | ------------- | ------------- | -------------|
|**phone** | **String** | 手机号 |  |
|**purpose** | [**PurposeEnum**](#PurposeEnum) | 验证码用途。 |  |



## Enum: PurposeEnum

| Name | Value |
|---- | -----|
| VERIFICATION_PURPOSE_UNSPECIFIED | &quot;VERIFICATION_PURPOSE_UNSPECIFIED&quot; |
| VERIFICATION_PURPOSE_REGISTRATION | &quot;VERIFICATION_PURPOSE_REGISTRATION&quot; |
| VERIFICATION_PURPOSE_LOGIN | &quot;VERIFICATION_PURPOSE_LOGIN&quot; |
| VERIFICATION_PURPOSE_UPDATE_EMAIL | &quot;VERIFICATION_PURPOSE_UPDATE_EMAIL&quot; |
| VERIFICATION_PURPOSE_UPDATE_PHONE | &quot;VERIFICATION_PURPOSE_UPDATE_PHONE&quot; |
| VERIFICATION_PURPOSE_PASSWORD_RESET | &quot;VERIFICATION_PURPOSE_PASSWORD_RESET&quot; |



