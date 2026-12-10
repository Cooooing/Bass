# Api

Api 表示 BFF API 目录项。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **string** | API ID。 | [optional] [default to undefined]
**realm** | **string** | 登录域。 | [optional] [default to undefined]
**operation_code** | **string** | 稳定 operation 编码。 | [optional] [default to undefined]
**name** | **string** | API 名称。 | [optional] [default to undefined]
**authorization_required** | **boolean** | 是否需要角色权限授权。 | [optional] [default to undefined]
**active** | **boolean** | 是否启用。 | [optional] [default to undefined]

## Example

```typescript
import { Api } from '@bass/bff_bbs_admin-sdk-axios';

const instance: Api = {
    id,
    realm,
    operation_code,
    name,
    authorization_required,
    active,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
