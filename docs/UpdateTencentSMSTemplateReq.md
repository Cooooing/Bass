
# UpdateTencentSMSTemplateReq

更新请求。

## Properties

Name | Type
------------ | -------------
`ruleId` | string
`smsSdkAppId` | string
`signName` | string
`providerTemplateId` | string
`paramTemplates` | Array&lt;string&gt;

## Example

```typescript
import type { UpdateTencentSMSTemplateReq } from '@bass/bff_bbs_admin-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "ruleId": null,
  "smsSdkAppId": null,
  "signName": null,
  "providerTemplateId": null,
  "paramTemplates": null,
} satisfies UpdateTencentSMSTemplateReq

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as UpdateTencentSMSTemplateReq
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


