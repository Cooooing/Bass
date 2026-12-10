# CreateAuthorArticlePinReq

创建作者文章置顶的请求参数。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**article_id** | **string** | 必填，文章 ID。 | [default to undefined]
**duration** | **string** | 必填，正整数分钟的置顶时长。 | [default to undefined]

## Example

```typescript
import { CreateAuthorArticlePinReq } from '@bass/bff_bbs-sdk-axios';

const instance: CreateAuthorArticlePinReq = {
    article_id,
    duration,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
