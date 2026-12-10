
# CreateEmojiShareResp

创建EmojiShare 的响应数据。

## Properties

Name | Type
------------ | -------------
`code` | string
`expiresInSeconds` | string

## Example

```typescript
import type { CreateEmojiShareResp } from '@bass/bff_bbs-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "code": null,
  "expiresInSeconds": null,
} satisfies CreateEmojiShareResp

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as CreateEmojiShareResp
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


