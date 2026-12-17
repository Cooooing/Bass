
# ListAvailableScheduledTasksResp

查询SchedulerAvailableScheduledTasks 的响应数据。

## Properties

Name | Type
------------ | -------------
`rows` | [Array&lt;RespAvailableTask&gt;](RespAvailableTask.md)

## Example

```typescript
import type { ListAvailableScheduledTasksResp } from '@bass/bff_bbs_admin-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "rows": null,
} satisfies ListAvailableScheduledTasksResp

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as ListAvailableScheduledTasksResp
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


