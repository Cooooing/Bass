
# UpsertRoleReq

保存请求。

## Properties

Name | Type
------------ | -------------
`id` | string
`realm` | string
`name` | string
`description` | string
`enabled` | boolean

## Example

```typescript
import type { UpsertRoleReq } from '@bass/bff_bbs_admin-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "id": null,
  "realm": null,
  "name": null,
  "description": null,
  "enabled": null,
} satisfies UpsertRoleReq

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as UpsertRoleReq
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


