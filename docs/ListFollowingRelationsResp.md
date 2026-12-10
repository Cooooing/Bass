# ListFollowingRelationsResp

查询FollowingRelations 的响应数据。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**page** | [**PageResp**](PageResp.md) | 分页结果 | [optional] [default to undefined]
**rows** | [**Array&lt;Relation&gt;**](Relation.md) | 账号关系列表 | [optional] [default to undefined]

## Example

```typescript
import { ListFollowingRelationsResp } from '@bass/bff_bbs-sdk-axios';

const instance: ListFollowingRelationsResp = {
    page,
    rows,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
