
# EnterArticleLotteryReq

报名文章Lottery 的请求参数。

## Properties

Name | Type
------------ | -------------
`articleId` | string
`entered` | boolean

## Example

```typescript
import type { EnterArticleLotteryReq } from '@bass/bff_bbs-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "articleId": null,
  "entered": null,
} satisfies EnterArticleLotteryReq

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as EnterArticleLotteryReq
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


