# ListFollowingArticlesResp

查询Following文章 的响应数据。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**page** | [**PageResp**](PageResp.md) | 分页结果 | [optional] [default to undefined]
**rows** | [**Array&lt;ArticleListItem&gt;**](ArticleListItem.md) | 文章列表 | [optional] [default to undefined]

## Example

```typescript
import { ListFollowingArticlesResp } from '@bass/bff_bbs-sdk-axios';

const instance: ListFollowingArticlesResp = {
    page,
    rows,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
