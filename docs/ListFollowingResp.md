# ListFollowingResp

查询Following 的响应数据。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**page** | [**PageResp**](PageResp.md) | 分页参数。 | [optional] [default to undefined]
**rows** | [**Array&lt;AccountProfileListItem&gt;**](AccountProfileListItem.md) | 结果列表。 | [optional] [default to undefined]

## Example

```typescript
import { ListFollowingResp } from '@bass/bff_bbs-sdk-axios';

const instance: ListFollowingResp = {
    page,
    rows,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
