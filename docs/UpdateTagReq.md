
# UpdateTagReq

更新标签 的请求参数。

## Properties

Name | Type
------------ | -------------
`tagId` | string
`tag` | [ReqTag](ReqTag.md)

## Example

```typescript
import type { UpdateTagReq } from '@bass/bff_bbs-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "tagId": null,
  "tag": null,
} satisfies UpdateTagReq

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as UpdateTagReq
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


