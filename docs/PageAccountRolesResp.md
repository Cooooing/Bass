# PageAccountRolesResp

查询响应。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**rows** | [**Array&lt;AccountRole&gt;**](AccountRole.md) | 当前有效角色。 | [optional] [default to undefined]
**page** | [**PageResp**](PageResp.md) | 分页结果。 | [optional] [default to undefined]

## Example

```typescript
import { PageAccountRolesResp } from '@bass/bff_bbs_admin-sdk-axios';

const instance: PageAccountRolesResp = {
    rows,
    page,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
