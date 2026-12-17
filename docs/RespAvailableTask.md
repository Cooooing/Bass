# RespAvailableTask

查询SchedulerAvailableScheduledTasks 操作使用的 Available任务 数据。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**handler_name** | **string** | 代码内任务处理器。 | [optional] [default to undefined]
**title** | **string** | 展示标题。 | [optional] [default to undefined]
**description** | **string** | 任务说明。 | [optional] [default to undefined]

## Example

```typescript
import { RespAvailableTask } from '@bass/bff_bbs_admin-sdk-axios';

const instance: RespAvailableTask = {
    handler_name,
    title,
    description,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
