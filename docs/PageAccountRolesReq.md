
# PageAccountRolesReq

查询请求。

## Properties

Name | Type
------------ | -------------
`userId` | string
`realm` | string
`page` | [PageReq](PageReq.md)

## Example

```typescript
import type { PageAccountRolesReq } from '@bass/bff_bbs_admin-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "userId": null,
  "realm": null,
  "page": null,
} satisfies PageAccountRolesReq

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as PageAccountRolesReq
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


