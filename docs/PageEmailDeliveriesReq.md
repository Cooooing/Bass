
# PageEmailDeliveriesReq

Req contains email delivery filters.

## Properties

Name | Type
------------ | -------------
`page` | [PageReq](PageReq.md)
`receiverId` | string
`eventId` | string
`batchId` | string
`notificationType` | string
`status` | string
`createdAfter` | Date
`createdBefore` | Date

## Example

```typescript
import type { PageEmailDeliveriesReq } from '@bass/bff_bbs_admin-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "page": null,
  "receiverId": null,
  "eventId": null,
  "batchId": null,
  "notificationType": null,
  "status": null,
  "createdAfter": null,
  "createdBefore": null,
} satisfies PageEmailDeliveriesReq

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as PageEmailDeliveriesReq
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


