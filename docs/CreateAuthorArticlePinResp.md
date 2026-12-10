
# CreateAuthorArticlePinResp

创建作者文章置顶的响应数据。

## Properties

Name | Type
------------ | -------------
`pin` | [ArticlePin](ArticlePin.md)
`pointsCost` | string

## Example

```typescript
import type { CreateAuthorArticlePinResp } from '@bass/bff_bbs-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "pin": null,
  "pointsCost": null,
} satisfies CreateAuthorArticlePinResp

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as CreateAuthorArticlePinResp
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


