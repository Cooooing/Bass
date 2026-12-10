
# RespPinnedComment

查询评论Threads 操作使用的 置顶评论 数据。

## Properties

Name | Type
------------ | -------------
`thread` | [RespCommentThread](RespCommentThread.md)

## Example

```typescript
import type { RespPinnedComment } from '@bass/bff_bbs-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "thread": null,
} satisfies RespPinnedComment

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as RespPinnedComment
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


