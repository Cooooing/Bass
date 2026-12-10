# PageWatchingMoonbreezesResp

分页查询WatchingMoonbreezes 的响应数据。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**rows** | [**Array&lt;Moonbreeze&gt;**](Moonbreeze.md) | 结果列表。 | [optional] [default to undefined]
**next_cursor** | **string** | 下一页游标。 | [optional] [default to undefined]

## Example

```typescript
import { PageWatchingMoonbreezesResp } from '@bass/bff_bbs-sdk-axios';

const instance: PageWatchingMoonbreezesResp = {
    rows,
    next_cursor,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
