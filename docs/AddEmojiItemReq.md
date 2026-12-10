
# AddEmojiItemReq

新增Emoji物品 的请求参数。

## Properties

Name | Type
------------ | -------------
`groupId` | string
`assetId` | string
`name` | string

## Example

```typescript
import type { AddEmojiItemReq } from '@bass/bff_bbs-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "groupId": null,
  "assetId": null,
  "name": null,
} satisfies AddEmojiItemReq

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as AddEmojiItemReq
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


