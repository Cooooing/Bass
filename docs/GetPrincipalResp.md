
# GetPrincipalResp

查询响应。

## Properties

Name | Type
------------ | -------------
`roles` | [Array&lt;RespRole&gt;](RespRole.md)
`permissions` | [Array&lt;RespPermission&gt;](RespPermission.md)

## Example

```typescript
import type { GetPrincipalResp } from '@bass/bff_bbs_admin-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "roles": null,
  "permissions": null,
} satisfies GetPrincipalResp

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as GetPrincipalResp
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


