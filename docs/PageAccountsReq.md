# PageAccountsReq

查询请求。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **string** | 账号 ID；未设置时不过滤。 | [optional] [default to undefined]
**name** | **string** | 账号名；未设置时不过滤。 | [optional] [default to undefined]
**nickname** | **string** | 昵称；未设置时不过滤。 | [optional] [default to undefined]
**email** | **string** | 邮箱地址；未设置时不过滤。 | [optional] [default to undefined]
**phone** | **string** | 手机号；未设置时不过滤。 | [optional] [default to undefined]
**status** | **string** | 账号状态；未设置时不过滤。 | [optional] [default to undefined]
**page** | [**PageReq**](PageReq.md) | 分页参数。 | [optional] [default to undefined]

## Example

```typescript
import { PageAccountsReq } from '@bass/bff_bbs_admin-sdk-axios';

const instance: PageAccountsReq = {
    id,
    name,
    nickname,
    email,
    phone,
    status,
    page,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
