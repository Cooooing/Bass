
# TriggerDelayedTaskResp

TriggerSchedulerDelayed任务 的响应数据。

## Properties

Name | Type
------------ | -------------
`row` | [DelayedTaskExecutionRecord](DelayedTaskExecutionRecord.md)

## Example

```typescript
import type { TriggerDelayedTaskResp } from '@bass/bff_bbs_admin-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "row": null,
} satisfies TriggerDelayedTaskResp

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as TriggerDelayedTaskResp
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


