
# PageEmailAnnouncementsReq

查询条件与分页参数。

## Properties

Name | Type
------------ | -------------
`page` | [PageReq](PageReq.md)
`query` | [NotificationEmailAnnouncementQuery](NotificationEmailAnnouncementQuery.md)

## Example

```typescript
import type { PageEmailAnnouncementsReq } from '@bass/bff_bbs_admin-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "page": null,
  "query": null,
} satisfies PageEmailAnnouncementsReq

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as PageEmailAnnouncementsReq
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


