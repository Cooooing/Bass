
# LoginAccountReq

登录账号 的请求参数。

## Properties

Name | Type
------------ | -------------
`email` | string
`password` | string

## Example

```typescript
import type { LoginAccountReq } from '@bass/bff_game_idle-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "email": null,
  "password": null,
} satisfies LoginAccountReq

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as LoginAccountReq
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


