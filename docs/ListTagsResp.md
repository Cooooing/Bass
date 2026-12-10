# ListTagsResp

查询Tags 的响应数据。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**page** | [**PageResp**](PageResp.md) | 分页结果 | [optional] [default to undefined]
**rows** | [**Array&lt;RespTag&gt;**](RespTag.md) | 标签列表 | [optional] [default to undefined]

## Example

```typescript
import { ListTagsResp } from '@bass/bff_bbs-sdk-axios';

const instance: ListTagsResp = {
    page,
    rows,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
