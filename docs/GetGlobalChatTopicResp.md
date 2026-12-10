
# GetGlobalChatTopicResp

获取全局聊天话题 的响应数据。

## Properties

Name | Type
------------ | -------------
`topic` | [GlobalChatTopic](GlobalChatTopic.md)

## Example

```typescript
import type { GetGlobalChatTopicResp } from '@bass/bff_bbs-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "topic": null,
} satisfies GetGlobalChatTopicResp

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as GetGlobalChatTopicResp
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


