
# CancelDelayedTaskExecutionReq

取消SchedulerDelayed任务Execution 的请求参数。

## Properties

Name | Type
------------ | -------------
`id` | string
`idempotencyKey` | string
`businessKey` | string

## Example

```typescript
import type { CancelDelayedTaskExecutionReq } from '@bass/bff_bbs_admin-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "id": null,
  "idempotencyKey": null,
  "businessKey": null,
} satisfies CancelDelayedTaskExecutionReq

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as CancelDelayedTaskExecutionReq
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


