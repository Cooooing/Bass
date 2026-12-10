# GetAccountEconomyResp

获取账号积分 的响应数据。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**balance** | **string** | 当前积分 | [optional] [default to undefined]
**total_income** | **string** | 累计获得 | [optional] [default to undefined]
**total_expense** | **string** | 累计消耗 | [optional] [default to undefined]

## Example

```typescript
import { GetAccountEconomyResp } from '@bass/bff_bbs-sdk-axios';

const instance: GetAccountEconomyResp = {
    balance,
    total_income,
    total_expense,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
