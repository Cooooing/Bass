
# ContentBusinessConfiguration

ContentBusinessConfiguration 是内容领域公开的业务配置聚合。

## Properties

Name | Type
------------ | -------------
`article` | [ArticleBusinessConfiguration](ArticleBusinessConfiguration.md)
`comment` | [CommentBusinessConfiguration](CommentBusinessConfiguration.md)

## Example

```typescript
import type { ContentBusinessConfiguration } from '@bass/bff_bbs-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "article": null,
  "comment": null,
} satisfies ContentBusinessConfiguration

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as ContentBusinessConfiguration
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


