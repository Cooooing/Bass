# UpdateTencentSMSTemplateReq

更新请求。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**rule_id** | **string** | 规则 ID。 | [optional] [default to undefined]
**sms_sdk_app_id** | **string** | 腾讯云短信应用 ID。 | [optional] [default to undefined]
**sign_name** | **string** | 短信签名。 | [optional] [default to undefined]
**provider_template_id** | **string** | 腾讯云模板 ID。 | [optional] [default to undefined]
**param_templates** | **Array&lt;string&gt;** | 有序模板参数模板。 | [optional] [default to undefined]

## Example

```typescript
import { UpdateTencentSMSTemplateReq } from '@bass/bff_bbs_admin-sdk-axios';

const instance: UpdateTencentSMSTemplateReq = {
    rule_id,
    sms_sdk_app_id,
    sign_name,
    provider_template_id,
    param_templates,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
