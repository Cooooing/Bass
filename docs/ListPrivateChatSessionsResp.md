# ListPrivateChatSessionsResp

查询私聊聊天Sessions 的响应数据。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**page** | [**PageResp**](PageResp.md) | 分页信息。 | [optional] [default to undefined]
**rows** | [**Array&lt;PrivateChatSession&gt;**](PrivateChatSession.md) | 会话列表。 | [optional] [default to undefined]

## Example

```typescript
import { ListPrivateChatSessionsResp } from '@bass/bff_bbs-sdk-axios';

const instance: ListPrivateChatSessionsResp = {
    page,
    rows,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
