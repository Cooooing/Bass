
# UpdateLarkWebhookTemplateReq

更新请求。

## Properties

Name | Type
------------ | -------------
`ruleId` | string
`webhookId` | string
`token` | string
`secret` | string
`msgType` | string
`contentTemplate` | string

## Example

```typescript
import type { UpdateLarkWebhookTemplateReq } from '@bass/bff_bbs_admin-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "ruleId": null,
  "webhookId": null,
  "token": null,
  "secret": null,
  "msgType": null,
  "contentTemplate": null,
} satisfies UpdateLarkWebhookTemplateReq

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as UpdateLarkWebhookTemplateReq
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


