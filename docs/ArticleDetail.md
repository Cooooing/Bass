
# ArticleDetail

文章Detail 的数据结构。

## Properties

Name | Type
------------ | -------------
`id` | string
`title` | string
`content` | string
`contentRender` | string
`hasPostscript` | boolean
`hasReward` | boolean
`rewardContent` | string
`rewardContentRender` | string
`rewardPoints` | number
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
`postscripts` | [Array&lt;ArticlePostscript&gt;](ArticlePostscript.md)
`publishStatus` | string
`visibility` | string
`restriction` | string
`editedAt` | Date
`tags` | [Array&lt;ArticleTag&gt;](ArticleTag.md)
`domains` | [Array&lt;ArticleDomain&gt;](ArticleDomain.md)
`city` | string
`acceptedCommentId` | string
`poll` | [ArticlePoll](ArticlePoll.md)
`lottery` | [ArticleLottery](ArticleLottery.md)
`pin` | [ArticlePin](ArticlePin.md)
`createdBy` | string
`updatedBy` | string
`createdAt` | Date
`updatedAt` | Date

## Example

```typescript
import type { ArticleDetail } from '@bass/bff_bbs-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "id": null,
  "title": null,
  "content": null,
  "contentRender": null,
  "hasPostscript": null,
  "hasReward": null,
  "rewardContent": null,
  "rewardContentRender": null,
  "rewardPoints": null,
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
  "postscripts": null,
  "publishStatus": null,
  "visibility": null,
  "restriction": null,
  "editedAt": null,
  "tags": null,
  "domains": null,
  "city": null,
  "acceptedCommentId": null,
  "poll": null,
  "lottery": null,
  "pin": null,
  "createdBy": null,
  "updatedBy": null,
  "createdAt": null,
  "updatedAt": null,
} satisfies ArticleDetail

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as ArticleDetail
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


