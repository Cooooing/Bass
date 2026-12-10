
# AddPostscriptResp

新增后记 的响应数据。

## Properties

Name | Type
------------ | -------------
`postscript` | [ArticlePostscript](ArticlePostscript.md)

## Example

```typescript
import type { AddPostscriptResp } from '@bass/bff_bbs-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "postscript": null,
} satisfies AddPostscriptResp

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as AddPostscriptResp
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


