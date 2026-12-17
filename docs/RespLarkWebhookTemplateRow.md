
# RespLarkWebhookTemplateRow

Lark webhook 模板。

## Properties

Name | Type
------------ | -------------
`ruleId` | string
`notificationType` | string
`language` | string
`webhookId` | string
`token` | string
`secret` | string
`msgType` | string
`contentTemplate` | string
`createdById` | string
`createdByName` | string
`createdAt` | Date
`updatedById` | string
`updatedByName` | string
`updatedAt` | Date

## Example

```typescript
import type { RespLarkWebhookTemplateRow } from '@bass/bff_bbs_admin-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "ruleId": null,
  "notificationType": null,
  "language": null,
  "webhookId": null,
  "token": null,
  "secret": null,
  "msgType": null,
  "contentTemplate": null,
  "createdById": null,
  "createdByName": null,
  "createdAt": null,
  "updatedById": null,
  "updatedByName": null,
  "updatedAt": null,
} satisfies RespLarkWebhookTemplateRow

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as RespLarkWebhookTemplateRow
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


