# PagePermissionsReq

查询请求。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**page** | [**PageReq**](PageReq.md) | 分页参数。 | [optional] [default to undefined]
**realm** | **string** | 登录域。 | [optional] [default to undefined]
**route** | **string** | 路由模糊查询文本；按忽略大小写的包含关系匹配，命中子节点时保留其祖先。 | [optional] [default to undefined]
**type** | **string** | 节点类型；未设置时不过滤。 | [optional] [default to undefined]
**enabled** | **boolean** | 是否启用；未设置时不过滤。 | [optional] [default to undefined]

## Example

```typescript
import { PagePermissionsReq } from '@bass/bff_bbs_admin-sdk-axios';

const instance: PagePermissionsReq = {
    page,
    realm,
    route,
    type,
    enabled,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
