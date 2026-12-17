
# RespStationDeliveryRow

A station delivery record with recipient display data.

## Properties

Name | Type
------------ | -------------
`id` | string
`receiverId` | string
`receiverName` | string
`notificationType` | string
`eventId` | string
`batchId` | string
`title` | string
`content` | string
`status` | string
`readAt` | Date
`createdAt` | Date

## Example

```typescript
import type { RespStationDeliveryRow } from '@bass/bff_bbs_admin-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "id": null,
  "receiverId": null,
  "receiverName": null,
  "notificationType": null,
  "eventId": null,
  "batchId": null,
  "title": null,
  "content": null,
  "status": null,
  "readAt": null,
  "createdAt": null,
} satisfies RespStationDeliveryRow

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as RespStationDeliveryRow
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


