# RespEmailTemplateRow

邮件模板。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**rule_id** | **string** | 规则 ID。 | [optional] [default to undefined]
**notification_type** | **string** | 通知类型。 | [optional] [default to undefined]
**language** | **string** | 模板语言。 | [optional] [default to undefined]
**subject_template** | **string** | 邮件主题模板。 | [optional] [default to undefined]
**body_template** | **string** | 邮件正文模板。 | [optional] [default to undefined]
**content_type** | **string** | 邮件正文类型。 | [optional] [default to undefined]
**created_by_id** | **string** | 创建人用户 ID。 | [optional] [default to undefined]
**created_by_name** | **string** | 创建人用户名。 | [optional] [default to undefined]
**created_at** | **string** | 创建时间。 | [optional] [default to undefined]
**updated_by_id** | **string** | 更新人用户 ID。 | [optional] [default to undefined]
**updated_by_name** | **string** | 更新人用户名。 | [optional] [default to undefined]
**updated_at** | **string** | 更新时间。 | [optional] [default to undefined]

## Example

```typescript
import { RespEmailTemplateRow } from '@bass/bff_bbs_admin-sdk-axios';

const instance: RespEmailTemplateRow = {
    rule_id,
    notification_type,
    language,
    subject_template,
    body_template,
    content_type,
    created_by_id,
    created_by_name,
    created_at,
    updated_by_id,
    updated_by_name,
    updated_at,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
