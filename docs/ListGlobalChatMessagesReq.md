
# ListGlobalChatMessagesReq

查询全局聊天Messages 的请求参数。

## Properties

Name | Type
------------ | -------------
`beforeId` | string
`page` | [PageReq](PageReq.md)

## Example

```typescript
import type { ListGlobalChatMessagesReq } from '@bass/bff_bbs-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "beforeId": null,
  "page": null,
} satisfies ListGlobalChatMessagesReq

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as ListGlobalChatMessagesReq
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


