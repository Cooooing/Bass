# ListArticlesReq

查询文章 的请求参数。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**page** | [**PageReq**](PageReq.md) | 可选，分页参数 | [optional] [default to undefined]
**query** | [**ReqArticleQuery**](ReqArticleQuery.md) | 可选，查询条件 | [optional] [default to undefined]

## Example

```typescript
import { ListArticlesReq } from '@bass/bff_bbs-sdk-axios';

const instance: ListArticlesReq = {
    page,
    query,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
