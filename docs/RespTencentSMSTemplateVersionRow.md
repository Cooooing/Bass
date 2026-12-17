
# RespTencentSMSTemplateVersionRow

历史版本。

## Properties

Name | Type
------------ | -------------
`version` | string
`smsSdkAppId` | string
`signName` | string
`providerTemplateId` | string
`paramTemplates` | Array&lt;string&gt;
`createdById` | string
`createdByName` | string
`createdAt` | Date

## Example

```typescript
import type { RespTencentSMSTemplateVersionRow } from '@bass/bff_bbs_admin-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "version": null,
  "smsSdkAppId": null,
  "signName": null,
  "providerTemplateId": null,
  "paramTemplates": null,
  "createdById": null,
  "createdByName": null,
  "createdAt": null,
} satisfies RespTencentSMSTemplateVersionRow

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as RespTencentSMSTemplateVersionRow
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


