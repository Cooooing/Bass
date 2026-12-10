# LoginReq

登录请求。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**type** | **string** | 登录方式；首期支持账号密码。 | [optional] [default to undefined]
**password_credential** | [**ReqPasswordCredential**](ReqPasswordCredential.md) | 账号密码凭据。 | [optional] [default to undefined]

## Example

```typescript
import { LoginReq } from '@bass/bff_bbs_admin-sdk-axios';

const instance: LoginReq = {
    type,
    password_credential,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
