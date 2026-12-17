
# PageStationAnnouncementsReq

查询条件与分页参数。

## Properties

Name | Type
------------ | -------------
`page` | [PageReq](PageReq.md)
`query` | [StationAnnouncementQuery](StationAnnouncementQuery.md)

## Example

```typescript
import type { PageStationAnnouncementsReq } from '@bass/bff_bbs_admin-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "page": null,
  "query": null,
} satisfies PageStationAnnouncementsReq

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as PageStationAnnouncementsReq
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


