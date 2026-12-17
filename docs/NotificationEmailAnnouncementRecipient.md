
# NotificationEmailAnnouncementRecipient

NotificationEmailAnnouncementRecipient 表示邮件公告指定的收件人。

## Properties

Name | Type
------------ | -------------
`id` | string
`name` | string
`nickname` | string
`email` | string
`avatarUrl` | string

## Example

```typescript
import type { NotificationEmailAnnouncementRecipient } from '@bass/bff_bbs_admin-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "id": null,
  "name": null,
  "nickname": null,
  "email": null,
  "avatarUrl": null,
} satisfies NotificationEmailAnnouncementRecipient

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as NotificationEmailAnnouncementRecipient
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


