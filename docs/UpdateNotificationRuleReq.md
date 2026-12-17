
# UpdateNotificationRuleReq

更新请求。

## Properties

Name | Type
------------ | -------------
`id` | string
`enabled` | boolean

## Example

```typescript
import type { UpdateNotificationRuleReq } from '@bass/bff_bbs_admin-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "id": null,
  "enabled": null,
} satisfies UpdateNotificationRuleReq

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as UpdateNotificationRuleReq
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


