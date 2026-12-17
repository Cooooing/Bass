# PageLarkWebhookNotificationRulesReq

查询条件与分页参数。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**page** | [**PageReq**](PageReq.md) | 分页参数。 | [optional] [default to undefined]
**notification_type** | **string** | 通知类型筛选值。 | [optional] [default to undefined]
**language** | **string** | 通知语言筛选值。 | [optional] [default to undefined]
**enabled** | **boolean** | 是否启用。 | [optional] [default to undefined]

## Example

```typescript
import { PageLarkWebhookNotificationRulesReq } from '@bass/bff_bbs_admin-sdk-axios';

const instance: PageLarkWebhookNotificationRulesReq = {
    page,
    notification_type,
    language,
    enabled,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
