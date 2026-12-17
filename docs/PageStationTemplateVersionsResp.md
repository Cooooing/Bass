# PageStationTemplateVersionsResp

查询结果。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**rows** | [**Array&lt;RespStationTemplateVersionRow&gt;**](RespStationTemplateVersionRow.md) | 历史版本，按版本号倒序。 | [optional] [default to undefined]
**page** | [**PageResp**](PageResp.md) | 分页信息。 | [optional] [default to undefined]

## Example

```typescript
import { PageStationTemplateVersionsResp } from '@bass/bff_bbs_admin-sdk-axios';

const instance: PageStationTemplateVersionsResp = {
    rows,
    page,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
