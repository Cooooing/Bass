
# PrepareProfileImageUploadAccountResp

Prepare资料图片上传账号 的响应数据。

## Properties

Name | Type
------------ | -------------
`assetId` | string
`uploadUrl` | string
`formFields` | { [key: string]: string; }

## Example

```typescript
import type { PrepareProfileImageUploadAccountResp } from '@bass/bff_bbs-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "assetId": null,
  "uploadUrl": null,
  "formFields": null,
} satisfies PrepareProfileImageUploadAccountResp

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as PrepareProfileImageUploadAccountResp
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


