# UpdateDomainReq

更新领域 的请求参数。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**domain_id** | **string** | 领域 ID | [default to undefined]
**domain** | [**ReqDomain**](ReqDomain.md) | 领域信息 | [default to undefined]

## Example

```typescript
import { UpdateDomainReq } from '@bass/bff_bbs-sdk-axios';

const instance: UpdateDomainReq = {
    domain_id,
    domain,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
