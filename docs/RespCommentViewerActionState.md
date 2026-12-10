
# RespCommentViewerActionState

查询评论Threads 操作使用的 评论Viewer操作State 数据。

## Properties

Name | Type
------------ | -------------
`liked` | boolean
`thanked` | boolean

## Example

```typescript
import type { RespCommentViewerActionState } from '@bass/bff_bbs-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "liked": null,
  "thanked": null,
} satisfies RespCommentViewerActionState

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as RespCommentViewerActionState
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


