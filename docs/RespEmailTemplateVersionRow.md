
# RespEmailTemplateVersionRow

历史版本。

## Properties

Name | Type
------------ | -------------
`version` | string
`subjectTemplate` | string
`bodyTemplate` | string
`contentType` | string
`createdById` | string
`createdByName` | string
`createdAt` | Date

## Example

```typescript
import type { RespEmailTemplateVersionRow } from '@bass/bff_bbs_admin-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "version": null,
  "subjectTemplate": null,
  "bodyTemplate": null,
  "contentType": null,
  "createdById": null,
  "createdByName": null,
  "createdAt": null,
} satisfies RespEmailTemplateVersionRow

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as RespEmailTemplateVersionRow
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


