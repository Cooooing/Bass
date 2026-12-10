
# RenameEmojiGroupReq

RenameEmojiGroup 的请求参数。

## Properties

Name | Type
------------ | -------------
`groupId` | string
`name` | string

## Example

```typescript
import type { RenameEmojiGroupReq } from '@bass/bff_bbs-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "groupId": null,
  "name": null,
} satisfies RenameEmojiGroupReq

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as RenameEmojiGroupReq
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


