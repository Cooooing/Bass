# ListCommentRepliesResp

查询评论Replies 的响应数据。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**page** | [**PageResp**](PageResp.md) | 分页结果 | [optional] [default to undefined]
**rows** | [**Array&lt;CommentListItem&gt;**](CommentListItem.md) | 回复列表 | [optional] [default to undefined]

## Example

```typescript
import { ListCommentRepliesResp } from '@bass/bff_bbs-sdk-axios';

const instance: ListCommentRepliesResp = {
    page,
    rows,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
