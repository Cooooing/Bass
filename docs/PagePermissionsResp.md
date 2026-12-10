# PagePermissionsResp

查询响应。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**rows** | [**Array&lt;Permission&gt;**](Permission.md) | 根菜单分页结果；每个根菜单包含匹配节点及其必要祖先路径。 | [optional] [default to undefined]
**page** | [**PageResp**](PageResp.md) | 分页结果。 | [optional] [default to undefined]

## Example

```typescript
import { PagePermissionsResp } from '@bass/bff_bbs_admin-sdk-axios';

const instance: PagePermissionsResp = {
    rows,
    page,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
