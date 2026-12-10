
# GlobalChatMessage

全局聊天消息 的数据结构。

## Properties

Name | Type
------------ | -------------
`id` | string
`senderId` | string
`content` | string
`messageType` | string
`revoked` | boolean
`sender` | [GlobalChatMember](GlobalChatMember.md)
`createdAt` | Date
`revokedAt` | Date

## Example

```typescript
import type { GlobalChatMessage } from '@bass/bff_bbs-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "id": null,
  "senderId": null,
  "content": null,
  "messageType": null,
  "revoked": null,
  "sender": null,
  "createdAt": null,
  "revokedAt": null,
} satisfies GlobalChatMessage

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as GlobalChatMessage
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


