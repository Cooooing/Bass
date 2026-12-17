
# DelayedTaskVersion

延迟任务配置历史快照。

## Properties

Name | Type
------------ | -------------
`id` | string
`delayedTaskId` | string
`version` | string
`handlerName` | string
`title` | string
`description` | string
`enabled` | boolean
`timeoutSeconds` | number
`staleAfterSeconds` | number
`maxAttempts` | number
`misfirePolicy` | string
`createdAt` | Date
`updatedAt` | Date

## Example

```typescript
import type { DelayedTaskVersion } from '@bass/bff_bbs_admin-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "id": null,
  "delayedTaskId": null,
  "version": null,
  "handlerName": null,
  "title": null,
  "description": null,
  "enabled": null,
  "timeoutSeconds": null,
  "staleAfterSeconds": null,
  "maxAttempts": null,
  "misfirePolicy": null,
  "createdAt": null,
  "updatedAt": null,
} satisfies DelayedTaskVersion

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as DelayedTaskVersion
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


