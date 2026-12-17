
# ReqScheduledTasksQuery

分页查询SchedulerScheduledTasks 操作使用的 查询 数据。

## Properties

Name | Type
------------ | -------------
`ids` | Array&lt;string&gt;
`handlerName` | string
`title` | string
`enabled` | boolean

## Example

```typescript
import type { ReqScheduledTasksQuery } from '@bass/bff_bbs_admin-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "ids": null,
  "handlerName": null,
  "title": null,
  "enabled": null,
} satisfies ReqScheduledTasksQuery

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as ReqScheduledTasksQuery
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


