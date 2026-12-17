
# PageDelayedTaskExecutionRecordsReq

分页查询SchedulerDelayed任务ExecutionRecords 的请求参数。

## Properties

Name | Type
------------ | -------------
`page` | [PageReq](PageReq.md)
`query` | [ReqDelayedTaskExecutionRecordsQuery](ReqDelayedTaskExecutionRecordsQuery.md)

## Example

```typescript
import type { PageDelayedTaskExecutionRecordsReq } from '@bass/bff_bbs_admin-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "page": null,
  "query": null,
} satisfies PageDelayedTaskExecutionRecordsReq

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as PageDelayedTaskExecutionRecordsReq
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


