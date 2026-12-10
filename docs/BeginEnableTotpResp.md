# BeginEnableTotpResp

Begin启用Totp 的响应数据。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**url** | **string** | TOTP 绑定 URL | [optional] [default to undefined]
**qr_code** | **string** | TOTP 二维码图片数据 | [optional] [default to undefined]

## Example

```typescript
import { BeginEnableTotpResp } from '@bass/bff_bbs-sdk-axios';

const instance: BeginEnableTotpResp = {
    url,
    qr_code,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
