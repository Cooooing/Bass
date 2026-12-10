
# LoginReq

登录请求。

## Properties

Name | Type
------------ | -------------
`type` | string
`passwordCredential` | [ReqPasswordCredential](ReqPasswordCredential.md)

## Example

```typescript
import type { LoginReq } from '@bass/bff_bbs_admin-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "type": null,
  "passwordCredential": null,
} satisfies LoginReq

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as LoginReq
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


