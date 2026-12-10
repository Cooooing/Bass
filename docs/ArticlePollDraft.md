
# ArticlePollDraft

文章投票草稿 的数据结构。

## Properties

Name | Type
------------ | -------------
`options` | Array&lt;string&gt;
`endsAt` | Date
`maxChoices` | number

## Example

```typescript
import type { ArticlePollDraft } from '@bass/bff_bbs-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "options": null,
  "endsAt": null,
  "maxChoices": null,
} satisfies ArticlePollDraft

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as ArticlePollDraft
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


