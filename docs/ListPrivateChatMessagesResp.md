# ListPrivateChatMessagesResp

查询私聊聊天Messages 的响应数据。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**page** | [**PageResp**](PageResp.md) | 分页信息。 | [optional] [default to undefined]
**rows** | [**Array&lt;PrivateChatMessage&gt;**](PrivateChatMessage.md) | 消息列表。 | [optional] [default to undefined]

## Example

```typescript
import { ListPrivateChatMessagesResp } from '@bass/bff_bbs-sdk-axios';

const instance: ListPrivateChatMessagesResp = {
    page,
    rows,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
