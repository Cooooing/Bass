
# UpsertBadgeDraftReq

Req 缺失 draft_id 时创建，存在时更新。

## Properties

Name | Type
------------ | -------------
`draftId` | string
`name` | string
`description` | string
`renderSpec` | [RenderSpec](RenderSpec.md)

## Example

```typescript
import type { UpsertBadgeDraftReq } from '@bass/bff_bbs-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "draftId": null,
  "name": null,
  "description": null,
  "renderSpec": null,
} satisfies UpsertBadgeDraftReq

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as UpsertBadgeDraftReq
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


