
# RespPermission

管理端 UI 权限节点。

## Properties

Name | Type
------------ | -------------
`id` | string
`type` | string
`parentId` | string
`route` | string
`icon` | string
`sort` | number

## Example

```typescript
import type { RespPermission } from '@bass/bff_bbs_admin-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "id": null,
  "type": null,
  "parentId": null,
  "route": null,
  "icon": null,
  "sort": null,
} satisfies RespPermission

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as RespPermission
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


