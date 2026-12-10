# PageCollectedArticlesResp

分页查询Collected文章 的响应数据。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**page** | [**PageResp**](PageResp.md) | 分页结果 | [optional] [default to undefined]
**rows** | [**Array&lt;ArticleListItem&gt;**](ArticleListItem.md) | 收藏文章列表 | [optional] [default to undefined]

## Example

```typescript
import { PageCollectedArticlesResp } from '@bass/bff_bbs-sdk-axios';

const instance: PageCollectedArticlesResp = {
    page,
    rows,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
