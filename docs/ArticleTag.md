
# ArticleTag

文章标签 的数据结构。

## Properties

Name | Type
------------ | -------------
`id` | string
`code` | string
`name` | string
`icon` | string
`domainId` | string

## Example

```typescript
import type { ArticleTag } from '@bass/bff_bbs-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "id": null,
  "code": null,
  "name": null,
  "icon": null,
  "domainId": null,
} satisfies ArticleTag

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as ArticleTag
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


