# ListDomainsReq

查询Domains 的请求参数。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**page** | [**PageReq**](PageReq.md) | 分页参数 | [optional] [default to undefined]
**query** | [**ReqDomainQuery**](ReqDomainQuery.md) | 查询条件 | [optional] [default to undefined]

## Example

```typescript
import { ListDomainsReq } from '@bass/bff_bbs-sdk-axios';

const instance: ListDomainsReq = {
    page,
    query,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
