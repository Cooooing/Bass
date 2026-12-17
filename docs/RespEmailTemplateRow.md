
# RespEmailTemplateRow

邮件模板。

## Properties

Name | Type
------------ | -------------
`ruleId` | string
`notificationType` | string
`language` | string
`subjectTemplate` | string
`bodyTemplate` | string
`contentType` | string
`createdById` | string
`createdByName` | string
`createdAt` | Date
`updatedById` | string
`updatedByName` | string
`updatedAt` | Date

## Example

```typescript
import type { RespEmailTemplateRow } from '@bass/bff_bbs_admin-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "ruleId": null,
  "notificationType": null,
  "language": null,
  "subjectTemplate": null,
  "bodyTemplate": null,
  "contentType": null,
  "createdById": null,
  "createdByName": null,
  "createdAt": null,
  "updatedById": null,
  "updatedByName": null,
  "updatedAt": null,
} satisfies RespEmailTemplateRow

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as RespEmailTemplateRow
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


