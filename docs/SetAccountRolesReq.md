
# SetAccountRolesReq

保存请求。

## Properties

Name | Type
------------ | -------------
`userId` | string
`realm` | string
`assignments` | [Array&lt;AccountRoleAssignment&gt;](AccountRoleAssignment.md)

## Example

```typescript
import type { SetAccountRolesReq } from '@bass/bff_bbs_admin-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "userId": null,
  "realm": null,
  "assignments": null,
} satisfies SetAccountRolesReq

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as SetAccountRolesReq
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


