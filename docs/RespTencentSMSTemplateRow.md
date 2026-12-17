
# RespTencentSMSTemplateRow

腾讯云短信模板。

## Properties

Name | Type
------------ | -------------
`ruleId` | string
`notificationType` | string
`language` | string
`smsSdkAppId` | string
`signName` | string
`providerTemplateId` | string
`paramTemplates` | Array&lt;string&gt;
`createdById` | string
`createdByName` | string
`createdAt` | Date
`updatedById` | string
`updatedByName` | string
`updatedAt` | Date

## Example

```typescript
import type { RespTencentSMSTemplateRow } from '@bass/bff_bbs_admin-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "ruleId": null,
  "notificationType": null,
  "language": null,
  "smsSdkAppId": null,
  "signName": null,
  "providerTemplateId": null,
  "paramTemplates": null,
  "createdById": null,
  "createdByName": null,
  "createdAt": null,
  "updatedById": null,
  "updatedByName": null,
  "updatedAt": null,
} satisfies RespTencentSMSTemplateRow

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as RespTencentSMSTemplateRow
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


