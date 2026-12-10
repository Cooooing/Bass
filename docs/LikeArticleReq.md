
# LikeArticleReq

点赞文章 的请求参数。

## Properties

Name | Type
------------ | -------------
`articleId` | string
`active` | boolean

## Example

```typescript
import type { LikeArticleReq } from '@bass/bff_bbs-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "articleId": null,
  "active": null,
} satisfies LikeArticleReq

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as LikeArticleReq
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


