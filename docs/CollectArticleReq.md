# CollectArticleReq

收藏文章 的请求参数。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**article_id** | **string** | 必填，文章 ID | [default to undefined]
**active** | **boolean** | 必填，是否收藏 | [default to undefined]

## Example

```typescript
import { CollectArticleReq } from '@bass/bff_bbs-sdk-axios';

const instance: CollectArticleReq = {
    article_id,
    active,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
