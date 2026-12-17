# UpdateStationTemplateReq

更新请求。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**rule_id** | **string** | 规则 ID。 | [optional] [default to undefined]
**title_template** | **string** | 站内信标题模板。 | [optional] [default to undefined]
**content_template** | **string** | 站内信正文模板。 | [optional] [default to undefined]

## Example

```typescript
import { UpdateStationTemplateReq } from '@bass/bff_bbs_admin-sdk-axios';

const instance: UpdateStationTemplateReq = {
    rule_id,
    title_template,
    content_template,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
