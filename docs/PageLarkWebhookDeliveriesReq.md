
# PageLarkWebhookDeliveriesReq

Req contains Lark delivery filters.

## Properties

Name | Type
------------ | -------------
`page` | [PageReq](PageReq.md)
`webhookId` | string
`eventId` | string
`notificationType` | string
`status` | string
`createdAfter` | Date
`createdBefore` | Date

## Example

```typescript
import type { PageLarkWebhookDeliveriesReq } from '@bass/bff_bbs_admin-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "page": null,
  "webhookId": null,
  "eventId": null,
  "notificationType": null,
  "status": null,
  "createdAfter": null,
  "createdBefore": null,
} satisfies PageLarkWebhookDeliveriesReq

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as PageLarkWebhookDeliveriesReq
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


