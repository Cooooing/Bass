
# ReqDelayedTaskExecutionRecordsQuery

分页查询SchedulerDelayed任务ExecutionRecords 操作使用的 查询 数据。

## Properties

Name | Type
------------ | -------------
`delayedTaskId` | string
`idempotencyKey` | string
`status` | string
`triggerType` | string
`scheduledAtRange` | [TimeRange](TimeRange.md)
`startedAtRange` | [TimeRange](TimeRange.md)
`finishedAtRange` | [TimeRange](TimeRange.md)
`durationMsRange` | [Int64Range](Int64Range.md)

## Example

```typescript
import type { ReqDelayedTaskExecutionRecordsQuery } from '@bass/bff_bbs_admin-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "delayedTaskId": null,
  "idempotencyKey": null,
  "status": null,
  "triggerType": null,
  "scheduledAtRange": null,
  "startedAtRange": null,
  "finishedAtRange": null,
  "durationMsRange": null,
} satisfies ReqDelayedTaskExecutionRecordsQuery

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as ReqDelayedTaskExecutionRecordsQuery
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


