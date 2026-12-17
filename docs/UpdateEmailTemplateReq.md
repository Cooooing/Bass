# UpdateEmailTemplateReq

更新请求。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**rule_id** | **string** | 规则 ID。 | [optional] [default to undefined]
**subject_template** | **string** | 邮件主题模板。 | [optional] [default to undefined]
**body_template** | **string** | 邮件正文模板。 | [optional] [default to undefined]
**content_type** | **string** | 邮件正文类型。 | [optional] [default to undefined]

## Example

```typescript
import { UpdateEmailTemplateReq } from '@bass/bff_bbs_admin-sdk-axios';

const instance: UpdateEmailTemplateReq = {
    rule_id,
    subject_template,
    body_template,
    content_type,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
