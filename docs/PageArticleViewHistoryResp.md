# PageArticleViewHistoryResp

分页查询文章浏览History 的响应数据。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**rows** | [**Array&lt;ArticleViewHistoryItem&gt;**](ArticleViewHistoryItem.md) | 结果列表。 | [optional] [default to undefined]
**page** | [**PageResp**](PageResp.md) | 分页参数。 | [optional] [default to undefined]

## Example

```typescript
import { PageArticleViewHistoryResp } from '@bass/bff_bbs-sdk-axios';

const instance: PageArticleViewHistoryResp = {
    rows,
    page,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
