
# ScheduledTaskExecutionRecord

Scheduled任务Execution记录 的数据结构。

## Properties

Name | Type
------------ | -------------
`id` | string
`scheduledTaskId` | string
`scheduledTaskVersion` | string
`triggerType` | string
`scheduleKey` | string
`scheduledAt` | Date
`startedAt` | Date
`finishedAt` | Date
`durationMs` | string
`status` | string
`attempt` | number
`maxAttempts` | number
`timeoutSeconds` | number
`workerId` | string
`payload` | string
`lastError` | string
`traceId` | string
`misfirePolicy` | string
`staleAfterSeconds` | number
`operatorId` | string
`canceledById` | string
`createdAt` | Date
`updatedAt` | Date
`taskTitle` | string
`operatorName` | string
`canceledByName` | string
`taskHandlerName` | string

## Example

```typescript
import type { ScheduledTaskExecutionRecord } from '@bass/bff_bbs_admin-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "id": null,
  "scheduledTaskId": null,
  "scheduledTaskVersion": null,
  "triggerType": null,
  "scheduleKey": null,
  "scheduledAt": null,
  "startedAt": null,
  "finishedAt": null,
  "durationMs": null,
  "status": null,
  "attempt": null,
  "maxAttempts": null,
  "timeoutSeconds": null,
  "workerId": null,
  "payload": null,
  "lastError": null,
  "traceId": null,
  "misfirePolicy": null,
  "staleAfterSeconds": null,
  "operatorId": null,
  "canceledById": null,
  "createdAt": null,
  "updatedAt": null,
  "taskTitle": null,
  "operatorName": null,
  "canceledByName": null,
  "taskHandlerName": null,
} satisfies ScheduledTaskExecutionRecord

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as ScheduledTaskExecutionRecord
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


