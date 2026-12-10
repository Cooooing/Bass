# CreateAuthorArticlePinResp

创建作者文章置顶的响应数据。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**pin** | [**ArticlePin**](ArticlePin.md) | 确认后的当前置顶状态。 | [optional] [default to undefined]
**points_cost** | **string** | 本次确认的积分成本。 | [optional] [default to undefined]

## Example

```typescript
import { CreateAuthorArticlePinResp } from '@bass/bff_bbs-sdk-axios';

const instance: CreateAuthorArticlePinResp = {
    pin,
    points_cost,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
