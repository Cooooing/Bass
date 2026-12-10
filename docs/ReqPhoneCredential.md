
# ReqPhoneCredential

登录 操作使用的 PhoneCredential 数据。

## Properties

Name | Type
------------ | -------------
`phone` | string
`code` | string

## Example

```typescript
import type { ReqPhoneCredential } from '@bass/bff_bbs-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "phone": null,
  "code": null,
} satisfies ReqPhoneCredential

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as ReqPhoneCredential
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


