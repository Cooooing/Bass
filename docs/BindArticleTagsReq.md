# BindArticleTagsReq

绑定文章Tags 的请求参数。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**article_id** | **string** | 文章 ID | [default to undefined]
**tag_ids** | **Array&lt;string&gt;** | 标签 ID 列表 | [default to undefined]

## Example

```typescript
import { BindArticleTagsReq } from '@bass/bff_bbs-sdk-axios';

const instance: BindArticleTagsReq = {
    article_id,
    tag_ids,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
