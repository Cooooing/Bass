# LoginAccountResp

登录账号 的响应数据。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**access_token** | **string** | 访问令牌 | [optional] [default to undefined]
**refresh_token** | **string** | 刷新令牌 | [optional] [default to undefined]
**access_token_expires_at** | **string** | 访问令牌过期时间 | [optional] [default to undefined]
**refresh_token_expires_at** | **string** | 刷新令牌过期时间 | [optional] [default to undefined]
**session_expires_at** | **string** | session 过期时间 | [optional] [default to undefined]
**user_id** | **string** | 当前账号 ID | [optional] [default to undefined]
**name** | **string** | 账号名 | [optional] [default to undefined]
**nickname** | **string** | 昵称 | [optional] [default to undefined]

## Example

```typescript
import { LoginAccountResp } from '@bass/bff_game_idle-sdk-axios';

const instance: LoginAccountResp = {
    access_token,
    refresh_token,
    access_token_expires_at,
    refresh_token_expires_at,
    session_expires_at,
    user_id,
    name,
    nickname,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
