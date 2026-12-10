# ListFollowersReq

查询Followers 的请求参数。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**name** | **string** | 名称。 | [default to undefined]
**page** | [**PageReq**](PageReq.md) | 分页参数。 | [optional] [default to undefined]

## Example

```typescript
import { ListFollowersReq } from '@bass/bff_bbs-sdk-axios';

const instance: ListFollowersReq = {
    name,
    page,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
