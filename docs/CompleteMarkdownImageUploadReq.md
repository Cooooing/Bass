# CompleteMarkdownImageUploadReq

完成Markdown图片上传 的请求参数。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**hash** | **string** | 文件 SHA-256；回调尚未入库时返回可重试的未找到错误。 | [default to undefined]

## Example

```typescript
import { CompleteMarkdownImageUploadReq } from '@bass/bff_bbs-sdk-axios';

const instance: CompleteMarkdownImageUploadReq = {
    hash,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
