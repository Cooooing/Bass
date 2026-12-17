# RespEmailTemplateVersionRow

历史版本。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**version** | **string** | 版本号。 | [optional] [default to undefined]
**subject_template** | **string** | 邮件主题模板快照。 | [optional] [default to undefined]
**body_template** | **string** | 邮件正文模板快照。 | [optional] [default to undefined]
**content_type** | **string** | 邮件正文类型快照。 | [optional] [default to undefined]
**created_by_id** | **string** | 操作人用户 ID。 | [optional] [default to undefined]
**created_by_name** | **string** | 操作人用户名。 | [optional] [default to undefined]
**created_at** | **string** | 变更时间。 | [optional] [default to undefined]

## Example

```typescript
import { RespEmailTemplateVersionRow } from '@bass/bff_bbs_admin-sdk-axios';

const instance: RespEmailTemplateVersionRow = {
    version,
    subject_template,
    body_template,
    content_type,
    created_by_id,
    created_by_name,
    created_at,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
