
# ArticleListItem

文章查询物品 的数据结构。

## Properties

Name | Type
------------ | -------------
`id` | string
`title` | string
`content` | string
`contentRender` | string
`hasPostscript` | boolean
`hasReward` | boolean
`type` | string
`statement` | string
`commentable` | boolean
`viewCount` | number
`thankCount` | number
`likeCount` | number
`collectCount` | number
`watchCount` | number
`rewardCount` | number
`replyCount` | number
`authorUser` | [AccountProfile](AccountProfile.md)
`lastReplyUser` | [AccountProfile](AccountProfile.md)
`lastReplyAt` | Date
`coverImageUrl` | string
`viewerActionState` | [ArticleViewerActionState](ArticleViewerActionState.md)
`publishedAt` | Date
`publishStatus` | string
`visibility` | string
`restriction` | string
`editedAt` | Date
`tags` | [Array&lt;ArticleTag&gt;](ArticleTag.md)
`domains` | [Array&lt;ArticleDomain&gt;](ArticleDomain.md)
`pin` | [ArticlePin](ArticlePin.md)
`createdBy` | string
`updatedBy` | string
`createdAt` | Date
`updatedAt` | Date

## Example

```typescript
import type { ArticleListItem } from '@bass/bff_bbs-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "id": null,
  "title": null,
  "content": null,
  "contentRender": null,
  "hasPostscript": null,
  "hasReward": null,
  "type": null,
  "statement": null,
  "commentable": null,
  "viewCount": null,
  "thankCount": null,
  "likeCount": null,
  "collectCount": null,
  "watchCount": null,
  "rewardCount": null,
  "replyCount": null,
  "authorUser": null,
  "lastReplyUser": null,
  "lastReplyAt": null,
  "coverImageUrl": null,
  "viewerActionState": null,
  "publishedAt": null,
  "publishStatus": null,
  "visibility": null,
  "restriction": null,
  "editedAt": null,
  "tags": null,
  "domains": null,
  "pin": null,
  "createdBy": null,
  "updatedBy": null,
  "createdAt": null,
  "updatedAt": null,
} satisfies ArticleListItem

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as ArticleListItem
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


