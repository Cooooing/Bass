# Moonbreeze

清风 的数据结构。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **string** | 唯一编号。 | [optional] [default to undefined]
**content** | **string** | 内容。 | [optional] [default to undefined]
**author** | [**AccountProfile**](AccountProfile.md) | author。 | [optional] [default to undefined]
**city** | **string** | 城市名称。 | [optional] [default to undefined]
**created_at** | **string** | 创建时间。 | [optional] [default to undefined]

## Example

```typescript
import { Moonbreeze } from '@bass/bff_bbs-sdk-axios';

const instance: Moonbreeze = {
    id,
    content,
    author,
    city,
    created_at,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
