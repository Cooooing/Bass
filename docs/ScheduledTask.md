
# ScheduledTask

Scheduled任务 的数据结构。

## Properties

Name | Type
------------ | -------------
`id` | string
`handlerName` | string
`title` | string
`description` | string
`enabled` | boolean
`cronSpec` | string
`payload` | string
`timeoutSeconds` | number
`allowOverlap` | boolean
`maxAttempts` | number
`misfirePolicy` | string
`staleAfterSeconds` | number
`createdAt` | Date
`updatedAt` | Date
`updatedById` | string
`updatedByName` | string

## Example

```typescript
import type { ScheduledTask } from '@bass/bff_bbs_admin-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "id": null,
  "handlerName": null,
  "title": null,
  "description": null,
  "enabled": null,
  "cronSpec": null,
  "payload": null,
  "timeoutSeconds": null,
  "allowOverlap": null,
  "maxAttempts": null,
  "misfirePolicy": null,
  "staleAfterSeconds": null,
  "createdAt": null,
  "updatedAt": null,
  "updatedById": null,
  "updatedByName": null,
} satisfies ScheduledTask

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as ScheduledTask
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


