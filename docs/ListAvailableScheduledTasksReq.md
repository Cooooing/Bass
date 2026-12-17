
# ListAvailableScheduledTasksReq

查询SchedulerAvailableScheduledTasks 的请求参数。

## Properties

Name | Type
------------ | -------------
`query` | [ReqQuery](ReqQuery.md)

## Example

```typescript
import type { ListAvailableScheduledTasksReq } from '@bass/bff_bbs_admin-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "query": null,
} satisfies ListAvailableScheduledTasksReq

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as ListAvailableScheduledTasksReq
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


