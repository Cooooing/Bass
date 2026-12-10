
# PageMemberMoonbreezesReq

分页查询成员Moonbreezes 的请求参数。

## Properties

Name | Type
------------ | -------------
`name` | string
`cursor` | string
`size` | number

## Example

```typescript
import type { PageMemberMoonbreezesReq } from '@bass/bff_bbs-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "name": null,
  "cursor": null,
  "size": null,
} satisfies PageMemberMoonbreezesReq

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as PageMemberMoonbreezesReq
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


