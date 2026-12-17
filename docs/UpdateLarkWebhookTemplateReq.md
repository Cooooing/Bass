# UpdateLarkWebhookTemplateReq

更新请求。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**rule_id** | **string** | 规则 ID。 | [optional] [default to undefined]
**webhook_id** | **string** | Lark webhook 配置标识。 | [optional] [default to undefined]
**token** | **string** | 飞书机器人访问令牌。 | [optional] [default to undefined]
**secret** | **string** | Lark webhook 签名密钥。 | [optional] [default to undefined]
**msg_type** | **string** | Lark 消息类型。 | [optional] [default to undefined]
**content_template** | **string** | Lark content 对象模板。 | [optional] [default to undefined]

## Example

```typescript
import { UpdateLarkWebhookTemplateReq } from '@bass/bff_bbs_admin-sdk-axios';

const instance: UpdateLarkWebhookTemplateReq = {
    rule_id,
    webhook_id,
    token,
    secret,
    msg_type,
    content_template,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
