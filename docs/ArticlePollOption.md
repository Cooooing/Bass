# ArticlePollOption

文章投票Option 的数据结构。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **string** | 选项 ID | [optional] [default to undefined]
**content** | **string** | 选项内容 | [optional] [default to undefined]
**vote_count** | **number** | 可见时的票数 | [optional] [default to undefined]

## Example

```typescript
import { ArticlePollOption } from '@bass/bff_bbs-sdk-axios';

const instance: ArticlePollOption = {
    id,
    content,
    vote_count,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
