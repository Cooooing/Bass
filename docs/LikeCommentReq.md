
# LikeCommentReq

点赞评论 的请求参数。

## Properties

Name | Type
------------ | -------------
`id` | string
`active` | boolean

## Example

```typescript
import type { LikeCommentReq } from '@bass/bff_bbs-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "id": null,
  "active": null,
} satisfies LikeCommentReq

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as LikeCommentReq
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


