
# Permission

Permission 表示管理端 UI 权限节点。

## Properties

Name | Type
------------ | -------------
`id` | string
`realm` | string
`description` | string
`type` | string
`parentId` | string
`route` | string
`icon` | string
`sort` | number
`enabled` | boolean
`apiIds` | Array&lt;string&gt;
`createdBy` | [AccountReference](AccountReference.md)
`updatedBy` | [AccountReference](AccountReference.md)
`createdAt` | Date
`updatedAt` | Date
`children` | [Array&lt;Permission&gt;](Permission.md)

## Example

```typescript
import type { Permission } from '@bass/bff_bbs_admin-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "id": null,
  "realm": null,
  "description": null,
  "type": null,
  "parentId": null,
  "route": null,
  "icon": null,
  "sort": null,
  "enabled": null,
  "apiIds": null,
  "createdBy": null,
  "updatedBy": null,
  "createdAt": null,
  "updatedAt": null,
  "children": null,
} satisfies Permission

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as Permission
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


