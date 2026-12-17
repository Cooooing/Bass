
# NotificationRuleRow

NotificationRuleRow 通知规则行。

## Properties

Name | Type
------------ | -------------
`id` | string
`notificationType` | string
`channel` | string
`language` | string
`enabled` | boolean
`createdById` | string
`createdByName` | string
`createdAt` | Date
`updatedById` | string
`updatedByName` | string
`updatedAt` | Date

## Example

```typescript
import type { NotificationRuleRow } from '@bass/bff_bbs_admin-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "id": null,
  "notificationType": null,
  "channel": null,
  "language": null,
  "enabled": null,
  "createdById": null,
  "createdByName": null,
  "createdAt": null,
  "updatedById": null,
  "updatedByName": null,
  "updatedAt": null,
} satisfies NotificationRuleRow

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as NotificationRuleRow
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


