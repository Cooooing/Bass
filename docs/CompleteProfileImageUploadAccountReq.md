
# CompleteProfileImageUploadAccountReq

完成资料图片上传账号 的请求参数。

## Properties

Name | Type
------------ | -------------
`purpose` | string
`hash` | string

## Example

```typescript
import type { CompleteProfileImageUploadAccountReq } from '@bass/bff_bbs-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "purpose": null,
  "hash": null,
} satisfies CompleteProfileImageUploadAccountReq

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as CompleteProfileImageUploadAccountReq
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


