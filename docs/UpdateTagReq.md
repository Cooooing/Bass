# UpdateTagReq

更新标签 的请求参数。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**tag_id** | **string** | 标签 ID | [default to undefined]
**tag** | [**ReqTag**](ReqTag.md) | 标签信息 | [default to undefined]

## Example

```typescript
import { UpdateTagReq } from '@bass/bff_bbs-sdk-axios';

const instance: UpdateTagReq = {
    tag_id,
    tag,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
