
# RespNotification

查询Notifications 操作使用的 通知 数据。

## Properties

Name | Type
------------ | -------------
`id` | string
`eventId` | string
`receiverId` | string
`notificationType` | string
`title` | string
`content` | string
`readAt` | Date
`createdAt` | Date
`updatedAt` | Date

## Example

```typescript
import type { RespNotification } from '@bass/bff_bbs-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "id": null,
  "eventId": null,
  "receiverId": null,
  "notificationType": null,
  "title": null,
  "content": null,
  "readAt": null,
  "createdAt": null,
  "updatedAt": null,
} satisfies RespNotification

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as RespNotification
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


