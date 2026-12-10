# GlobalChatOnlineMember

全局聊天Online成员 的数据结构。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**user_id** | **string** | 在线账号 ID。 | [optional] [default to undefined]
**name** | **string** | 用户名。 | [optional] [default to undefined]
**nickname** | **string** | 昵称。 | [optional] [default to undefined]
**avatar_url** | **string** | 头像地址。 | [optional] [default to undefined]

## Example

```typescript
import { GlobalChatOnlineMember } from '@bass/bff_bbs-sdk-axios';

const instance: GlobalChatOnlineMember = {
    user_id,
    name,
    nickname,
    avatar_url,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
