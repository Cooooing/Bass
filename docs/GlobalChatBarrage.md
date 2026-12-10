
# GlobalChatBarrage

全局聊天Barrage 的数据结构。

## Properties

Name | Type
------------ | -------------
`id` | string
`userId` | string
`content` | string
`pointsCost` | string
`sender` | [GlobalChatMember](GlobalChatMember.md)
`createdAt` | Date

## Example

```typescript
import type { GlobalChatBarrage } from '@bass/bff_bbs-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "id": null,
  "userId": null,
  "content": null,
  "pointsCost": null,
  "sender": null,
  "createdAt": null,
} satisfies GlobalChatBarrage

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as GlobalChatBarrage
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


