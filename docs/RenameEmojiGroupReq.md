# RenameEmojiGroupReq

RenameEmojiGroup 的请求参数。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**group_id** | **string** | 待修改分组 ID。 | [optional] [default to undefined]
**name** | **string** | 新分组名称。 | [optional] [default to undefined]

## Example

```typescript
import { RenameEmojiGroupReq } from '@bass/bff_bbs-sdk-axios';

const instance: RenameEmojiGroupReq = {
    group_id,
    name,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
