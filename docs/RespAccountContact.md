
# RespAccountContact

登录 操作使用的 账号Contact 数据。

## Properties

Name | Type
------------ | -------------
`userId` | string
`email` | string
`phone` | string

## Example

```typescript
import type { RespAccountContact } from '@bass/bff_bbs-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "userId": null,
  "email": null,
  "phone": null,
} satisfies RespAccountContact

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as RespAccountContact
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


