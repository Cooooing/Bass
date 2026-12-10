# GetPrincipalResp

查询响应。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**roles** | [**Array&lt;RespRole&gt;**](RespRole.md) | 当前账号拥有的启用角色。 | [optional] [default to undefined]
**permissions** | [**Array&lt;RespPermission&gt;**](RespPermission.md) | 可见菜单和按钮权限树的扁平节点。 | [optional] [default to undefined]

## Example

```typescript
import { GetPrincipalResp } from '@bass/bff_bbs_admin-sdk-axios';

const instance: GetPrincipalResp = {
    roles,
    permissions,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
