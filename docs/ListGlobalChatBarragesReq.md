
# ListGlobalChatBarragesReq

查询全局聊天Barrages 的请求参数。

## Properties

Name | Type
------------ | -------------
`userId` | string
`page` | [PageReq](PageReq.md)

## Example

```typescript
import type { ListGlobalChatBarragesReq } from '@bass/bff_bbs-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "userId": null,
  "page": null,
} satisfies ListGlobalChatBarragesReq

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as ListGlobalChatBarragesReq
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


