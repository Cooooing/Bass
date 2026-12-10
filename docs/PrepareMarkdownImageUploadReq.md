
# PrepareMarkdownImageUploadReq

PrepareMarkdown图片上传 的请求参数。

## Properties

Name | Type
------------ | -------------
`hash` | string
`mimeType` | string
`size` | string

## Example

```typescript
import type { PrepareMarkdownImageUploadReq } from '@bass/bff_bbs-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "hash": null,
  "mimeType": null,
  "size": null,
} satisfies PrepareMarkdownImageUploadReq

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as PrepareMarkdownImageUploadReq
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


