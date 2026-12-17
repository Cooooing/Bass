
# NotificationEmailAnnouncementQuery

NotificationEmailAnnouncementQuery 定义邮件公告筛选条件。

## Properties

Name | Type
------------ | -------------
`subject` | string
`isGlobal` | boolean
`scheduledAtRange` | [TimeRange](TimeRange.md)
`createdAtRange` | [TimeRange](TimeRange.md)

## Example

```typescript
import type { NotificationEmailAnnouncementQuery } from '@bass/bff_bbs_admin-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "subject": null,
  "isGlobal": null,
  "scheduledAtRange": null,
  "createdAtRange": null,
} satisfies NotificationEmailAnnouncementQuery

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as NotificationEmailAnnouncementQuery
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


