# ListScheduledTaskVersionsResp

定时任务历史版本列表。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**page** | [**PageResp**](PageResp.md) | 分页结果。 | [optional] [default to undefined]
**rows** | [**Array&lt;ScheduledTaskVersion&gt;**](ScheduledTaskVersion.md) | 配置快照，按版本号倒序排列。 | [optional] [default to undefined]

## Example

```typescript
import { ListScheduledTaskVersionsResp } from '@bass/bff_bbs_admin-sdk-axios';

const instance: ListScheduledTaskVersionsResp = {
    page,
    rows,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
