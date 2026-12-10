
# AccountReference

AccountReference 表示用于后台展示的轻量账号引用。

## Properties

Name | Type
------------ | -------------
`id` | string
`name` | string
`nickname` | string

## Example

```typescript
import type { AccountReference } from '@bass/bff_bbs_admin-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "id": null,
  "name": null,
  "nickname": null,
} satisfies AccountReference

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as AccountReference
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


