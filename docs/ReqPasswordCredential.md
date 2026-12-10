
# ReqPasswordCredential

账号密码凭据。

## Properties

Name | Type
------------ | -------------
`account` | string
`password` | string
`code` | string

## Example

```typescript
import type { ReqPasswordCredential } from '@bass/bff_bbs_admin-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "account": null,
  "password": null,
  "code": null,
} satisfies ReqPasswordCredential

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as ReqPasswordCredential
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


