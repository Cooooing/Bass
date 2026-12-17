
# ListDelayedTaskVersionsReq

查询指定延迟任务版本的请求。

## Properties

Name | Type
------------ | -------------
`delayedTaskId` | string
`page` | [PageReq](PageReq.md)

## Example

```typescript
import type { ListDelayedTaskVersionsReq } from '@bass/bff_bbs_admin-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "delayedTaskId": null,
  "page": null,
} satisfies ListDelayedTaskVersionsReq

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as ListDelayedTaskVersionsReq
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


