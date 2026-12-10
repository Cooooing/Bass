
# PageWatchingMoonbreezesReq

分页查询WatchingMoonbreezes 的请求参数。

## Properties

Name | Type
------------ | -------------
`cursor` | string
`size` | number

## Example

```typescript
import type { PageWatchingMoonbreezesReq } from '@bass/bff_bbs-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "cursor": null,
  "size": null,
} satisfies PageWatchingMoonbreezesReq

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as PageWatchingMoonbreezesReq
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


