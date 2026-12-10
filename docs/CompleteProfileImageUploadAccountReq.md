# CompleteProfileImageUploadAccountReq

完成资料图片上传账号 的请求参数。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**purpose** | **string** | purpose。 | [default to undefined]
**hash** | **string** | 文件 SHA-256；回调尚未入库时返回可重试错误 | [default to undefined]

## Example

```typescript
import { CompleteProfileImageUploadAccountReq } from '@bass/bff_bbs-sdk-axios';

const instance: CompleteProfileImageUploadAccountReq = {
    purpose,
    hash,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
