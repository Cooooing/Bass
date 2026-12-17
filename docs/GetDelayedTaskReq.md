
# GetDelayedTaskReq

获取SchedulerDelayed任务 的请求参数。

## Properties

Name | Type
------------ | -------------
`id` | string
`handlerName` | string

## Example

```typescript
import type { GetDelayedTaskReq } from '@bass/bff_bbs_admin-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "id": null,
  "handlerName": null,
} satisfies GetDelayedTaskReq

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as GetDelayedTaskReq
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


