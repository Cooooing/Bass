# ArticleBusinessConfiguration

ArticleBusinessConfiguration 是文章的通用业务配置。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**thank_points** | **string** | 感谢文章时转赠的积分数量。 | [optional] [default to undefined]
**reward_setup_points** | **string** | 发布含打赏区文章时扣除的积分数量。 | [optional] [default to undefined]
**pin_points** | **string** | 个人文章置顶的单个计费单位积分价格。 | [optional] [default to undefined]
**pin_duration** | **string** | 个人文章置顶的单个计费单位时长。 | [optional] [default to undefined]
**author_pin_default_rank** | **number** | 个人置顶默认排序值。 | [optional] [default to undefined]
**pin_total_limit** | **number** | 全站有效置顶上限，非正数表示不限制。 | [optional] [default to undefined]
**pin_domain_limit** | **number** | 单个领域有效置顶上限，非正数表示不限制。 | [optional] [default to undefined]
**pin_tag_limit** | **number** | 单个标签有效置顶上限，非正数表示不限制。 | [optional] [default to undefined]
**author_pin_limit** | **number** | 单个作者有效个人置顶上限，非正数表示不限制。 | [optional] [default to undefined]
**pin_max_duration** | **string** | 单次个人置顶允许的最大时长，非正数表示不限制。 | [optional] [default to undefined]

## Example

```typescript
import { ArticleBusinessConfiguration } from '@bass/bff_bbs-sdk-axios';

const instance: ArticleBusinessConfiguration = {
    thank_points,
    reward_setup_points,
    pin_points,
    pin_duration,
    author_pin_default_rank,
    pin_total_limit,
    pin_domain_limit,
    pin_tag_limit,
    author_pin_limit,
    pin_max_duration,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
