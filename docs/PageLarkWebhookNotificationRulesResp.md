# PageLarkWebhookNotificationRulesResp

通知规则分页结果。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**rows** | [**Array&lt;NotificationRuleRow&gt;**](NotificationRuleRow.md) | 规则列表。 | [optional] [default to undefined]
**page** | [**PageResp**](PageResp.md) | 分页信息。 | [optional] [default to undefined]

## Example

```typescript
import { PageLarkWebhookNotificationRulesResp } from '@bass/bff_bbs_admin-sdk-axios';

const instance: PageLarkWebhookNotificationRulesResp = {
    rows,
    page,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
