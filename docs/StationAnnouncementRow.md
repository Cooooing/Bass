
# StationAnnouncementRow

StationAnnouncementRow 表示公告批次及其审计信息。

## Properties

Name | Type
------------ | -------------
`id` | string
`isGlobal` | boolean
`userIds` | Array&lt;string&gt;
`title` | string
`content` | string
`scheduledAt` | Date
`createdById` | string
`createdByName` | string
`createdAt` | Date
`recipients` | [Array&lt;StationAnnouncementRecipient&gt;](StationAnnouncementRecipient.md)

## Example

```typescript
import type { StationAnnouncementRow } from '@bass/bff_bbs_admin-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "id": null,
  "isGlobal": null,
  "userIds": null,
  "title": null,
  "content": null,
  "scheduledAt": null,
  "createdById": null,
  "createdByName": null,
  "createdAt": null,
  "recipients": null,
} satisfies StationAnnouncementRow

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as StationAnnouncementRow
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


