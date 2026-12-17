
# ListScheduledTaskVersionsReq

查询指定定时任务版本的请求。

## Properties

Name | Type
------------ | -------------
`scheduledTaskId` | string
`page` | [PageReq](PageReq.md)

## Example

```typescript
import type { ListScheduledTaskVersionsReq } from '@bass/bff_bbs_admin-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "scheduledTaskId": null,
  "page": null,
} satisfies ListScheduledTaskVersionsReq

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as ListScheduledTaskVersionsReq
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


