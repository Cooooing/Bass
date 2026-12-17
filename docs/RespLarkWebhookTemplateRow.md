# RespLarkWebhookTemplateRow

Lark webhook 模板。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**rule_id** | **string** | 规则 ID。 | [optional] [default to undefined]
**notification_type** | **string** | 通知类型。 | [optional] [default to undefined]
**language** | **string** | 模板语言。 | [optional] [default to undefined]
**webhook_id** | **string** | Lark webhook 配置标识。 | [optional] [default to undefined]
**token** | **string** | 飞书机器人访问令牌。 | [optional] [default to undefined]
**secret** | **string** | Lark webhook 签名密钥。 | [optional] [default to undefined]
**msg_type** | **string** | Lark 消息类型。 | [optional] [default to undefined]
**content_template** | **string** | Lark content 对象模板。 | [optional] [default to undefined]
**created_by_id** | **string** | 创建人用户 ID。 | [optional] [default to undefined]
**created_by_name** | **string** | 创建人用户名。 | [optional] [default to undefined]
**created_at** | **string** | 创建时间。 | [optional] [default to undefined]
**updated_by_id** | **string** | 更新人用户 ID。 | [optional] [default to undefined]
**updated_by_name** | **string** | 更新人用户名。 | [optional] [default to undefined]
**updated_at** | **string** | 更新时间。 | [optional] [default to undefined]

## Example

```typescript
import { RespLarkWebhookTemplateRow } from '@bass/bff_bbs_admin-sdk-axios';

const instance: RespLarkWebhookTemplateRow = {
    rule_id,
    notification_type,
    language,
    webhook_id,
    token,
    secret,
    msg_type,
    content_template,
    created_by_id,
    created_by_name,
    created_at,
    updated_by_id,
    updated_by_name,
    updated_at,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
