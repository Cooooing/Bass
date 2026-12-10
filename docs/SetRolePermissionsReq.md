
# SetRolePermissionsReq

替换请求。

## Properties

Name | Type
------------ | -------------
`roleId` | string
`realm` | string
`permissionIds` | Array&lt;string&gt;

## Example

```typescript
import type { SetRolePermissionsReq } from '@bass/bff_bbs_admin-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "roleId": null,
  "realm": null,
  "permissionIds": null,
} satisfies SetRolePermissionsReq

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as SetRolePermissionsReq
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


