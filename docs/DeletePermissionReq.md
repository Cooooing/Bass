
# DeletePermissionReq

删除请求。

## Properties

Name | Type
------------ | -------------
`id` | string
`realm` | string

## Example

```typescript
import type { DeletePermissionReq } from '@bass/bff_bbs_admin-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "id": null,
  "realm": null,
} satisfies DeletePermissionReq

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as DeletePermissionReq
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


