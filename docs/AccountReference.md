# AccountReference

AccountReference 表示用于后台展示的轻量账号引用。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **string** | 账号 ID。 | [optional] [default to undefined]
**name** | **string** | 账号名。 | [optional] [default to undefined]
**nickname** | **string** | 昵称。 | [optional] [default to undefined]

## Example

```typescript
import { AccountReference } from '@bass/bff_bbs_admin-sdk-axios';

const instance: AccountReference = {
    id,
    name,
    nickname,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
