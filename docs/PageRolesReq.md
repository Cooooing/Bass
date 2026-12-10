# PageRolesReq

查询请求。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**page** | [**PageReq**](PageReq.md) | 分页参数。 | [optional] [default to undefined]
**realm** | **string** | 登录域。 | [optional] [default to undefined]
**name** | **string** | 角色名称；未设置时不过滤。 | [optional] [default to undefined]
**enabled** | **boolean** | 是否启用；未设置时不过滤。 | [optional] [default to undefined]

## Example

```typescript
import { PageRolesReq } from '@bass/bff_bbs_admin-sdk-axios';

const instance: PageRolesReq = {
    page,
    realm,
    name,
    enabled,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
