# ContentBusinessConfiguration

ContentBusinessConfiguration 是内容领域公开的业务配置聚合。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**article** | [**ArticleBusinessConfiguration**](ArticleBusinessConfiguration.md) | 文章业务配置。 | [optional] [default to undefined]
**comment** | [**CommentBusinessConfiguration**](CommentBusinessConfiguration.md) | 评论业务配置。 | [optional] [default to undefined]

## Example

```typescript
import { ContentBusinessConfiguration } from '@bass/bff_bbs-sdk-axios';

const instance: ContentBusinessConfiguration = {
    article,
    comment,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
