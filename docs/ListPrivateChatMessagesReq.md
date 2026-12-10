
# ListPrivateChatMessagesReq

查询私聊聊天Messages 的请求参数。

## Properties

Name | Type
------------ | -------------
`peerUserId` | string
`beforeId` | string
`page` | [PageReq](PageReq.md)

## Example

```typescript
import type { ListPrivateChatMessagesReq } from '@bass/bff_bbs-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "peerUserId": null,
  "beforeId": null,
  "page": null,
} satisfies ListPrivateChatMessagesReq

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as ListPrivateChatMessagesReq
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


