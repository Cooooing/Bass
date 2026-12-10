
# RespTotp

获取当前Totp 操作使用的 Totp 数据。

## Properties

Name | Type
------------ | -------------
`userId` | string
`enable` | boolean
`enableTime` | Date

## Example

```typescript
import type { RespTotp } from '@bass/bff_bbs-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "userId": null,
  "enable": null,
  "enableTime": null,
} satisfies RespTotp

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as RespTotp
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


