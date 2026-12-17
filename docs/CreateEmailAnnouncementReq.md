
# CreateEmailAnnouncementReq

创建请求。

## Properties

Name | Type
------------ | -------------
`isGlobal` | boolean
`userIds` | Array&lt;string&gt;
`subject` | string
`htmlBody` | string
`scheduledAt` | Date

## Example

```typescript
import type { CreateEmailAnnouncementReq } from '@bass/bff_bbs_admin-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "isGlobal": null,
  "userIds": null,
  "subject": null,
  "htmlBody": null,
  "scheduledAt": null,
} satisfies CreateEmailAnnouncementReq

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as CreateEmailAnnouncementReq
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


