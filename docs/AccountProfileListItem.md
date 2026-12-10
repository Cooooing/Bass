# AccountProfileListItem

账号资料查询物品 的数据结构。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**account** | [**AccountProfile**](AccountProfile.md) | 账号信息。 | [optional] [default to undefined]
**viewer_relation** | [**ProfileRelation**](ProfileRelation.md) | viewer_relation。 | [optional] [default to undefined]

## Example

```typescript
import { AccountProfileListItem } from '@bass/bff_bbs-sdk-axios';

const instance: AccountProfileListItem = {
    account,
    viewer_relation,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
