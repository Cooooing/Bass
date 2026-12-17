
# PageLarkWebhookNotificationRulesReq

查询条件与分页参数。

## Properties

Name | Type
------------ | -------------
`page` | [PageReq](PageReq.md)
`notificationType` | string
`language` | string
`enabled` | boolean

## Example

```typescript
import type { PageLarkWebhookNotificationRulesReq } from '@bass/bff_bbs_admin-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "page": null,
  "notificationType": null,
  "language": null,
  "enabled": null,
} satisfies PageLarkWebhookNotificationRulesReq

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as PageLarkWebhookNotificationRulesReq
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


