# ProfileRelation

资料关系 的数据结构。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**following** | **boolean** | following。 | [optional] [default to undefined]
**followed_by** | **boolean** | followed_by。 | [optional] [default to undefined]
**blocking** | **boolean** | blocking。 | [optional] [default to undefined]
**blocked_by** | **boolean** | blocked_by。 | [optional] [default to undefined]

## Example

```typescript
import { ProfileRelation } from '@bass/bff_bbs-sdk-axios';

const instance: ProfileRelation = {
    following,
    followed_by,
    blocking,
    blocked_by,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
