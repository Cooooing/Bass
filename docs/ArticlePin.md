# ArticlePin

ArticlePin 表示当前文章置顶状态。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**is_pinned** | **boolean** | 是否处于有效置顶状态。 | [optional] [default to undefined]
**rank** | **number** | 统一排序值。 | [optional] [default to undefined]
**pinned_at** | **string** | 置顶开始时间。 | [optional] [default to undefined]
**duration** | **string** | 个人置顶时长。 | [optional] [default to undefined]

## Example

```typescript
import { ArticlePin } from '@bass/bff_bbs-sdk-axios';

const instance: ArticlePin = {
    is_pinned,
    rank,
    pinned_at,
    duration,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
