# RespTencentSMSTemplateVersionRow

历史版本。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**version** | **string** | 版本号。 | [optional] [default to undefined]
**sms_sdk_app_id** | **string** | 腾讯云短信应用 ID 快照。 | [optional] [default to undefined]
**sign_name** | **string** | 短信签名快照。 | [optional] [default to undefined]
**provider_template_id** | **string** | 腾讯云模板 ID 快照。 | [optional] [default to undefined]
**param_templates** | **Array&lt;string&gt;** | 有序模板参数模板快照。 | [optional] [default to undefined]
**created_by_id** | **string** | 操作人用户 ID。 | [optional] [default to undefined]
**created_by_name** | **string** | 操作人用户名。 | [optional] [default to undefined]
**created_at** | **string** | 变更时间。 | [optional] [default to undefined]

## Example

```typescript
import { RespTencentSMSTemplateVersionRow } from '@bass/bff_bbs_admin-sdk-axios';

const instance: RespTencentSMSTemplateVersionRow = {
    version,
    sms_sdk_app_id,
    sign_name,
    provider_template_id,
    param_templates,
    created_by_id,
    created_by_name,
    created_at,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
