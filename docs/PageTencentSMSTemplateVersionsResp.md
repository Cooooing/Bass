
# PageTencentSMSTemplateVersionsResp

查询结果。

## Properties

Name | Type
------------ | -------------
`rows` | [Array&lt;RespTencentSMSTemplateVersionRow&gt;](RespTencentSMSTemplateVersionRow.md)
`page` | [PageResp](PageResp.md)

## Example

```typescript
import type { PageTencentSMSTemplateVersionsResp } from '@bass/bff_bbs_admin-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "rows": null,
  "page": null,
} satisfies PageTencentSMSTemplateVersionsResp

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as PageTencentSMSTemplateVersionsResp
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


