
# PrivateChatMember

私聊聊天成员 的数据结构。

## Properties

Name | Type
------------ | -------------
`userId` | string
`name` | string
`nickname` | string
`avatarUrl` | string
`online` | boolean

## Example

```typescript
import type { PrivateChatMember } from '@bass/bff_bbs-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "userId": null,
  "name": null,
  "nickname": null,
  "avatarUrl": null,
  "online": null,
} satisfies PrivateChatMember

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as PrivateChatMember
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


