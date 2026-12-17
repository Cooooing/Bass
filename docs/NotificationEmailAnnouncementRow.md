
# NotificationEmailAnnouncementRow

NotificationEmailAnnouncementRow 表示邮件公告批次及其审计信息。

## Properties

Name | Type
------------ | -------------
`id` | string
`isGlobal` | boolean
`userIds` | Array&lt;string&gt;
`subject` | string
`htmlBody` | string
`scheduledAt` | Date
`createdById` | string
`createdByName` | string
`createdAt` | Date
`recipients` | [Array&lt;NotificationEmailAnnouncementRecipient&gt;](NotificationEmailAnnouncementRecipient.md)

## Example

```typescript
import type { NotificationEmailAnnouncementRow } from '@bass/bff_bbs_admin-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "id": null,
  "isGlobal": null,
  "userIds": null,
  "subject": null,
  "htmlBody": null,
  "scheduledAt": null,
  "createdById": null,
  "createdByName": null,
  "createdAt": null,
  "recipients": null,
} satisfies NotificationEmailAnnouncementRow

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as NotificationEmailAnnouncementRow
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


