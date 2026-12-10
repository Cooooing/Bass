
# Role

Role 表示管理端角色。

## Properties

Name | Type
------------ | -------------
`id` | string
`realm` | string
`name` | string
`description` | string
`enabled` | boolean
`permissionIds` | Array&lt;string&gt;
`createdBy` | [AccountReference](AccountReference.md)
`updatedBy` | [AccountReference](AccountReference.md)
`createdAt` | Date
`updatedAt` | Date

## Example

```typescript
import type { Role } from '@bass/bff_bbs_admin-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "id": null,
  "realm": null,
  "name": null,
  "description": null,
  "enabled": null,
  "permissionIds": null,
  "createdBy": null,
  "updatedBy": null,
  "createdAt": null,
  "updatedAt": null,
} satisfies Role

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as Role
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


