
# UpdateEmailAccountReq

更新邮箱账号 的请求参数。

## Properties

Name | Type
------------ | -------------
`email` | string
`code` | string

## Example

```typescript
import type { UpdateEmailAccountReq } from '@bass/bff_bbs-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "email": null,
  "code": null,
} satisfies UpdateEmailAccountReq

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as UpdateEmailAccountReq
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


