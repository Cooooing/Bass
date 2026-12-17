
# RespLarkWebhookTemplateVersionRow

历史版本。

## Properties

Name | Type
------------ | -------------
`version` | string
`webhookId` | string
`token` | string
`secret` | string
`msgType` | string
`contentTemplate` | string
`createdById` | string
`createdByName` | string
`createdAt` | Date

## Example

```typescript
import type { RespLarkWebhookTemplateVersionRow } from '@bass/bff_bbs_admin-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "version": null,
  "webhookId": null,
  "token": null,
  "secret": null,
  "msgType": null,
  "contentTemplate": null,
  "createdById": null,
  "createdByName": null,
  "createdAt": null,
} satisfies RespLarkWebhookTemplateVersionRow

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as RespLarkWebhookTemplateVersionRow
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


