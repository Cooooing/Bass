
# PageScheduledTaskExecutionRecordsResp

分页查询SchedulerScheduled任务ExecutionRecords 的响应数据。

## Properties

Name | Type
------------ | -------------
`page` | [PageResp](PageResp.md)
`rows` | [Array&lt;ScheduledTaskExecutionRecord&gt;](ScheduledTaskExecutionRecord.md)

## Example

```typescript
import type { PageScheduledTaskExecutionRecordsResp } from '@bass/bff_bbs_admin-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "page": null,
  "rows": null,
} satisfies PageScheduledTaskExecutionRecordsResp

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as PageScheduledTaskExecutionRecordsResp
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


