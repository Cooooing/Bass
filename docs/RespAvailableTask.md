
# RespAvailableTask

查询SchedulerAvailableScheduledTasks 操作使用的 Available任务 数据。

## Properties

Name | Type
------------ | -------------
`handlerName` | string
`title` | string
`description` | string

## Example

```typescript
import type { RespAvailableTask } from '@bass/bff_bbs_admin-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "handlerName": null,
  "title": null,
  "description": null,
} satisfies RespAvailableTask

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as RespAvailableTask
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


