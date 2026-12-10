# PageAccountsResp

查询响应。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**rows** | [**Array&lt;RbacAccount&gt;**](RbacAccount.md) | 账号目录项。 | [optional] [default to undefined]
**page** | [**PageResp**](PageResp.md) | 分页结果。 | [optional] [default to undefined]

## Example

```typescript
import { PageAccountsResp } from '@bass/bff_bbs_admin-sdk-axios';

const instance: PageAccountsResp = {
    rows,
    page,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
