# RespLarkWebhookTemplateVersionRow

历史版本。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**version** | **string** | 版本号。 | [optional] [default to undefined]
**webhook_id** | **string** | Lark webhook 配置标识快照。 | [optional] [default to undefined]
**token** | **string** | 飞书机器人访问令牌快照。 | [optional] [default to undefined]
**secret** | **string** | Lark webhook 签名密钥快照。 | [optional] [default to undefined]
**msg_type** | **string** | Lark 消息类型快照。 | [optional] [default to undefined]
**content_template** | **string** | Lark content 对象模板快照。 | [optional] [default to undefined]
**created_by_id** | **string** | 操作人用户 ID。 | [optional] [default to undefined]
**created_by_name** | **string** | 操作人用户名。 | [optional] [default to undefined]
**created_at** | **string** | 变更时间。 | [optional] [default to undefined]

## Example

```typescript
import { RespLarkWebhookTemplateVersionRow } from '@bass/bff_bbs_admin-sdk-axios';

const instance: RespLarkWebhookTemplateVersionRow = {
    version,
    webhook_id,
    token,
    secret,
    msg_type,
    content_template,
    created_by_id,
    created_by_name,
    created_at,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
