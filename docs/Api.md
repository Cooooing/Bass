
# Api

Api 表示 BFF API 目录项。

## Properties

Name | Type
------------ | -------------
`id` | string
`realm` | string
`operationCode` | string
`name` | string
`authorizationRequired` | boolean
`active` | boolean

## Example

```typescript
import type { Api } from '@bass/bff_bbs_admin-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "id": null,
  "realm": null,
  "operationCode": null,
  "name": null,
  "authorizationRequired": null,
  "active": null,
} satisfies Api

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as Api
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


