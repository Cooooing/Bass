
# DeleteAPIsReq

删除请求。

## Properties

Name | Type
------------ | -------------
`realm` | string
`ids` | Array&lt;string&gt;

## Example

```typescript
import type { DeleteAPIsReq } from '@bass/bff_bbs_admin-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "realm": null,
  "ids": null,
} satisfies DeleteAPIsReq

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as DeleteAPIsReq
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


