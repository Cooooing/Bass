# MoveEmojiItemReq

MoveEmoji物品 的请求参数。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**item_id** | **string** | 待移动表情项 ID。 | [optional] [default to undefined]
**group_id** | **string** | 目标分组 ID。 | [optional] [default to undefined]

## Example

```typescript
import { MoveEmojiItemReq } from '@bass/bff_bbs-sdk-axios';

const instance: MoveEmojiItemReq = {
    item_id,
    group_id,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
