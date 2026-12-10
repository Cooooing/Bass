
# MoveEmojiItemReq

MoveEmoji物品 的请求参数。

## Properties

Name | Type
------------ | -------------
`itemId` | string
`groupId` | string

## Example

```typescript
import type { MoveEmojiItemReq } from '@bass/bff_bbs-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "itemId": null,
  "groupId": null,
} satisfies MoveEmojiItemReq

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as MoveEmojiItemReq
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


