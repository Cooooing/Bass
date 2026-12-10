
# StartPasswordResetReq

开始密码Reset 的请求参数。

## Properties

Name | Type
------------ | -------------
`email` | string
`phone` | string

## Example

```typescript
import type { StartPasswordResetReq } from '@bass/bff_bbs-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "email": null,
  "phone": null,
} satisfies StartPasswordResetReq

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as StartPasswordResetReq
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


