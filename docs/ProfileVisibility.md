
# ProfileVisibility

资料Visibility 的数据结构。

## Properties

Name | Type
------------ | -------------
`articleList` | boolean
`commentList` | boolean
`followerList` | boolean
`followingList` | boolean
`moonbreezeList` | boolean

## Example

```typescript
import type { ProfileVisibility } from '@bass/bff_bbs-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "articleList": null,
  "commentList": null,
  "followerList": null,
  "followingList": null,
  "moonbreezeList": null,
} satisfies ProfileVisibility

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as ProfileVisibility
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


