
# ArticlePin

ArticlePin 表示当前文章置顶状态。

## Properties

Name | Type
------------ | -------------
`isPinned` | boolean
`rank` | number
`pinnedAt` | Date
`duration` | string

## Example

```typescript
import type { ArticlePin } from '@bass/bff_bbs-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "isPinned": null,
  "rank": null,
  "pinnedAt": null,
  "duration": null,
} satisfies ArticlePin

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as ArticlePin
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


