
# UpdateCurrentPrivacySettingResp

更新当前隐私设置 的响应数据。

## Properties

Name | Type
------------ | -------------
`privacySetting` | [RespPrivacySetting](RespPrivacySetting.md)

## Example

```typescript
import type { UpdateCurrentPrivacySettingResp } from '@bass/bff_bbs-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "privacySetting": null,
} satisfies UpdateCurrentPrivacySettingResp

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as UpdateCurrentPrivacySettingResp
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


