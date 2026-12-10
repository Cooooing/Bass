# CreateEmojiShareResp

创建EmojiShare 的响应数据。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**code** | **string** | 高熵分享码。 | [optional] [default to undefined]
**expires_in_seconds** | **string** | 分享码剩余有效秒数。 | [optional] [default to undefined]

## Example

```typescript
import { CreateEmojiShareResp } from '@bass/bff_bbs-sdk-axios';

const instance: CreateEmojiShareResp = {
    code,
    expires_in_seconds,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
