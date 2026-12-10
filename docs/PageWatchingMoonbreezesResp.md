
# PageWatchingMoonbreezesResp

分页查询WatchingMoonbreezes 的响应数据。

## Properties

Name | Type
------------ | -------------
`rows` | [Array&lt;Moonbreeze&gt;](Moonbreeze.md)
`nextCursor` | string

## Example

```typescript
import type { PageWatchingMoonbreezesResp } from '@bass/bff_bbs-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "rows": null,
  "nextCursor": null,
} satisfies PageWatchingMoonbreezesResp

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as PageWatchingMoonbreezesResp
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


