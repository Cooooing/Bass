
# ListGlobalChatBarragesResp

查询全局聊天Barrages 的响应数据。

## Properties

Name | Type
------------ | -------------
`page` | [PageResp](PageResp.md)
`rows` | [Array&lt;GlobalChatBarrage&gt;](GlobalChatBarrage.md)

## Example

```typescript
import type { ListGlobalChatBarragesResp } from '@bass/bff_bbs-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "page": null,
  "rows": null,
} satisfies ListGlobalChatBarragesResp

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as ListGlobalChatBarragesResp
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


