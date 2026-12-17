
# ScheduledTaskVersion

定时任务配置历史快照。

## Properties

Name | Type
------------ | -------------
`id` | string
`scheduledTaskId` | string
`version` | string
`handlerName` | string
`title` | string
`description` | string
`enabled` | boolean
`cronSpec` | string
`payload` | string
`timeoutSeconds` | number
`staleAfterSeconds` | number
`maxAttempts` | number
`misfirePolicy` | string
`allowOverlap` | boolean
`createdAt` | Date
`updatedAt` | Date

## Example

```typescript
import type { ScheduledTaskVersion } from '@bass/bff_bbs_admin-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "id": null,
  "scheduledTaskId": null,
  "version": null,
  "handlerName": null,
  "title": null,
  "description": null,
  "enabled": null,
  "cronSpec": null,
  "payload": null,
  "timeoutSeconds": null,
  "staleAfterSeconds": null,
  "maxAttempts": null,
  "misfirePolicy": null,
  "allowOverlap": null,
  "createdAt": null,
  "updatedAt": null,
} satisfies ScheduledTaskVersion

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as ScheduledTaskVersion
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


