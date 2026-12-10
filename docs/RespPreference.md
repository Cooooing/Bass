
# RespPreference

更新当前Preferences 操作使用的 偏好 数据。

## Properties

Name | Type
------------ | -------------
`userId` | string
`timezone` | string
`theme` | string
`mobileTheme` | string
`language` | string

## Example

```typescript
import type { RespPreference } from '@bass/bff_bbs-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "userId": null,
  "timezone": null,
  "theme": null,
  "mobileTheme": null,
  "language": null,
} satisfies RespPreference

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as RespPreference
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


