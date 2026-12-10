
# ReqArticle

更新草稿文章 操作使用的 文章 数据。

## Properties

Name | Type
------------ | -------------
`title` | string
`content` | string
`rewardContent` | string
`rewardPoints` | number
`type` | string
`statement` | string
`commentable` | boolean
`poll` | [ArticlePollDraft](ArticlePollDraft.md)
`lottery` | [ArticleLotteryDraft](ArticleLotteryDraft.md)

## Example

```typescript
import type { ReqArticle } from '@bass/bff_bbs-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "title": null,
  "content": null,
  "rewardContent": null,
  "rewardPoints": null,
  "type": null,
  "statement": null,
  "commentable": null,
  "poll": null,
  "lottery": null,
} satisfies ReqArticle

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as ReqArticle
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


