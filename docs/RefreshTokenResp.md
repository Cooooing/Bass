# RefreshTokenResp

刷新响应。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**access_token** | **string** | 新访问令牌。 | [optional] [default to undefined]
**refresh_token** | **string** | 新刷新令牌。 | [optional] [default to undefined]
**access_token_expires_at** | **string** | 访问令牌过期时间。 | [optional] [default to undefined]
**refresh_token_expires_at** | **string** | 刷新令牌过期时间。 | [optional] [default to undefined]
**session_expires_at** | **string** | 会话绝对过期时间。 | [optional] [default to undefined]

## Example

```typescript
import { RefreshTokenResp } from '@bass/bff_bbs_admin-sdk-axios';

const instance: RefreshTokenResp = {
    access_token,
    refresh_token,
    access_token_expires_at,
    refresh_token_expires_at,
    session_expires_at,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
