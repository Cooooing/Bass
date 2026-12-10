# PageAPIsReq

查询请求。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**page** | [**PageReq**](PageReq.md) | 分页参数。 | [optional] [default to undefined]
**realm** | **string** | 登录域。 | [optional] [default to undefined]
**name** | **string** | API 名称；未设置时不过滤。 | [optional] [default to undefined]
**operation_code** | **string** | operation 编码；未设置时不过滤。 | [optional] [default to undefined]
**authorization_required** | **boolean** | 是否需要角色权限；未设置时不过滤。 | [optional] [default to undefined]
**active** | **boolean** | 是否启用；未设置时不过滤。 | [optional] [default to undefined]

## Example

```typescript
import { PageAPIsReq } from '@bass/bff_bbs_admin-sdk-axios';

const instance: PageAPIsReq = {
    page,
    realm,
    name,
    operation_code,
    authorization_required,
    active,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
