# ListGlobalChatMessagesResp

查询全局聊天Messages 的响应数据。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**page** | [**PageResp**](PageResp.md) | 分页信息。 | [optional] [default to undefined]
**rows** | [**Array&lt;GlobalChatMessage&gt;**](GlobalChatMessage.md) | 消息列表。 | [optional] [default to undefined]

## Example

```typescript
import { ListGlobalChatMessagesResp } from '@bass/bff_bbs-sdk-axios';

const instance: ListGlobalChatMessagesResp = {
    page,
    rows,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
