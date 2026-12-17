
# CreateStationAnnouncementReq

创建请求。

## Properties

Name | Type
------------ | -------------
`isGlobal` | boolean
`userIds` | Array&lt;string&gt;
`title` | string
`content` | string
`scheduledAt` | Date

## Example

```typescript
import type { CreateStationAnnouncementReq } from '@bass/bff_bbs_admin-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "isGlobal": null,
  "userIds": null,
  "title": null,
  "content": null,
  "scheduledAt": null,
} satisfies CreateStationAnnouncementReq

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as CreateStationAnnouncementReq
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


