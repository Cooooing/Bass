
# ListPointRecordsReq

查询积分Records 的请求参数。

## Properties

Name | Type
------------ | -------------
`name` | string
`page` | [PageReq](PageReq.md)

## Example

```typescript
import type { ListPointRecordsReq } from '@bass/bff_bbs-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "name": null,
  "page": null,
} satisfies ListPointRecordsReq

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as ListPointRecordsReq
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


