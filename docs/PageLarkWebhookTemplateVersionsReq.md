
# PageLarkWebhookTemplateVersionsReq

查询请求。

## Properties

Name | Type
------------ | -------------
`ruleId` | string
`page` | [PageReq](PageReq.md)

## Example

```typescript
import type { PageLarkWebhookTemplateVersionsReq } from '@bass/bff_bbs_admin-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "ruleId": null,
  "page": null,
} satisfies PageLarkWebhookTemplateVersionsReq

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as PageLarkWebhookTemplateVersionsReq
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


