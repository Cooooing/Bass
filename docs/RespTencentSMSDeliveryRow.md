
# RespTencentSMSDeliveryRow

An SMS delivery record with recipient display data.

## Properties

Name | Type
------------ | -------------
`id` | string
`receiverId` | string
`receiverName` | string
`receiverPhone` | string
`notificationType` | string
`eventId` | string
`signName` | string
`templateParams` | Array&lt;string&gt;
`status` | string
`providerResponse` | string
`createdAt` | Date
`sentAt` | Date

## Example

```typescript
import type { RespTencentSMSDeliveryRow } from '@bass/bff_bbs_admin-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "id": null,
  "receiverId": null,
  "receiverName": null,
  "receiverPhone": null,
  "notificationType": null,
  "eventId": null,
  "signName": null,
  "templateParams": null,
  "status": null,
  "providerResponse": null,
  "createdAt": null,
  "sentAt": null,
} satisfies RespTencentSMSDeliveryRow

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as RespTencentSMSDeliveryRow
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


