# RespCurrentAccount

获取当前账号 操作使用的 当前账号 数据。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**profile** | [**AccountProfile**](AccountProfile.md) | 账号展示资料 | [optional] [default to undefined]
**contact** | [**AccountContact**](AccountContact.md) | 账号联系方式 | [optional] [default to undefined]
**location** | [**ProfileLocation**](ProfileLocation.md) | 当前账号地理资料 | [optional] [default to undefined]

## Example

```typescript
import { RespCurrentAccount } from '@bass/bff_bbs-sdk-axios';

const instance: RespCurrentAccount = {
    profile,
    contact,
    location,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
