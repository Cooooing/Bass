
# PagePermissionsReq

查询请求。

## Properties

Name | Type
------------ | -------------
`page` | [PageReq](PageReq.md)
`realm` | string
`route` | string
`type` | string
`enabled` | boolean

## Example

```typescript
import type { PagePermissionsReq } from '@bass/bff_bbs_admin-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "page": null,
  "realm": null,
  "route": null,
  "type": null,
  "enabled": null,
} satisfies PagePermissionsReq

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as PagePermissionsReq
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


