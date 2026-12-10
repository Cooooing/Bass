
# AuthorizationBusinessConfiguration

AuthorizationBusinessConfiguration 是管理端授权领域的展示配置。

## Properties

Name | Type
------------ | -------------
`rootAccountName` | string
`rootRoleName` | string

## Example

```typescript
import type { AuthorizationBusinessConfiguration } from '@bass/bff_bbs_admin-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "rootAccountName": null,
  "rootRoleName": null,
} satisfies AuthorizationBusinessConfiguration

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as AuthorizationBusinessConfiguration
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


