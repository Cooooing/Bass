
# GetCurrentAccountResp

获取当前账号 的响应数据。

## Properties

Name | Type
------------ | -------------
`account` | [RespCurrentAccount](RespCurrentAccount.md)

## Example

```typescript
import type { GetCurrentAccountResp } from '@bass/bff_bbs-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "account": null,
} satisfies GetCurrentAccountResp

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as GetCurrentAccountResp
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


