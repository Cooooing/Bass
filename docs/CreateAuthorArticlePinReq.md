
# CreateAuthorArticlePinReq

创建作者文章置顶的请求参数。

## Properties

Name | Type
------------ | -------------
`articleId` | string
`duration` | string

## Example

```typescript
import type { CreateAuthorArticlePinReq } from '@bass/bff_bbs-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "articleId": null,
  "duration": null,
} satisfies CreateAuthorArticlePinReq

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as CreateAuthorArticlePinReq
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


