
# ListCommentThreadsResp

查询评论Threads 的响应数据。

## Properties

Name | Type
------------ | -------------
`page` | [PageResp](PageResp.md)
`rows` | [Array&lt;RespCommentThread&gt;](RespCommentThread.md)
`acceptedAnswer` | [RespPinnedComment](RespPinnedComment.md)
`pinnedComment` | [RespPinnedComment](RespPinnedComment.md)

## Example

```typescript
import type { ListCommentThreadsResp } from '@bass/bff_bbs-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "page": null,
  "rows": null,
  "acceptedAnswer": null,
  "pinnedComment": null,
} satisfies ListCommentThreadsResp

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as ListCommentThreadsResp
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


