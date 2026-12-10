# ArticleTag

文章标签 的数据结构。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **string** | 标签 ID | [optional] [default to undefined]
**code** | **string** | 稳定编码 | [optional] [default to undefined]
**name** | **string** | 标签名称 | [optional] [default to undefined]
**icon** | **string** | 图标 | [optional] [default to undefined]
**domain_id** | **string** | 所属领域 ID | [optional] [default to undefined]

## Example

```typescript
import { ArticleTag } from '@bass/bff_bbs-sdk-axios';

const instance: ArticleTag = {
    id,
    code,
    name,
    icon,
    domain_id,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
