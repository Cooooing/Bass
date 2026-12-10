
# CompletePasswordResetReq

完成密码Reset 的请求参数。

## Properties

Name | Type
------------ | -------------
`email` | string
`phone` | string
`code` | string
`newPassword` | string
`totpCode` | string

## Example

```typescript
import type { CompletePasswordResetReq } from '@bass/bff_bbs-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "email": null,
  "phone": null,
  "code": null,
  "newPassword": null,
  "totpCode": null,
} satisfies CompletePasswordResetReq

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as CompletePasswordResetReq
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


