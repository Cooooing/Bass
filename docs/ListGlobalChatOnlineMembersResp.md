
# ListGlobalChatOnlineMembersResp

查询全局聊天OnlineMembers 的响应数据。

## Properties

Name | Type
------------ | -------------
`rows` | [Array&lt;GlobalChatOnlineMember&gt;](GlobalChatOnlineMember.md)

## Example

```typescript
import type { ListGlobalChatOnlineMembersResp } from '@bass/bff_bbs-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "rows": null,
} satisfies ListGlobalChatOnlineMembersResp

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as ListGlobalChatOnlineMembersResp
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


