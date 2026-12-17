
# PageScheduledTaskExecutionRecordsReq

分页查询SchedulerScheduled任务ExecutionRecords 的请求参数。

## Properties

Name | Type
------------ | -------------
`page` | [PageReq](PageReq.md)
`query` | [ReqScheduledTaskExecutionRecordsQuery](ReqScheduledTaskExecutionRecordsQuery.md)

## Example

```typescript
import type { PageScheduledTaskExecutionRecordsReq } from '@bass/bff_bbs_admin-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "page": null,
  "query": null,
} satisfies PageScheduledTaskExecutionRecordsReq

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as PageScheduledTaskExecutionRecordsReq
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


