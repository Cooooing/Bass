# RespTotp

获取当前Totp 操作使用的 Totp 数据。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**user_id** | **string** | 账号 ID | [optional] [default to undefined]
**enable** | **boolean** | 是否启用 TOTP | [optional] [default to undefined]
**enable_time** | **string** | 启用时间 | [optional] [default to undefined]

## Example

```typescript
import { RespTotp } from '@bass/bff_bbs-sdk-axios';

const instance: RespTotp = {
    user_id,
    enable,
    enable_time,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
