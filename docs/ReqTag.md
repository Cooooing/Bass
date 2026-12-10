
# ReqTag

更新标签 操作使用的 标签 数据。

## Properties

Name | Type
------------ | -------------
`code` | string
`name` | string
`description` | string
`domainId` | string
`status` | string
`icon` | string
`sort` | number

## Example

```typescript
import type { ReqTag } from '@bass/bff_bbs-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "code": null,
  "name": null,
  "description": null,
  "domainId": null,
  "status": null,
  "icon": null,
  "sort": null,
} satisfies ReqTag

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as ReqTag
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


