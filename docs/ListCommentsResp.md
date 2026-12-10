# ListCommentsResp

查询Comments 的响应数据。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**page** | [**PageResp**](PageResp.md) | 分页结果 | [optional] [default to undefined]
**rows** | [**Array&lt;RespCommentListItem&gt;**](RespCommentListItem.md) | 评论列表 | [optional] [default to undefined]

## Example

```typescript
import { ListCommentsResp } from '@bass/bff_bbs-sdk-axios';

const instance: ListCommentsResp = {
    page,
    rows,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
