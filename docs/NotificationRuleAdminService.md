# \NotificationRuleAdminService

All URIs are relative to *http://localhost*

Method | HTTP request | Description
------------- | ------------- | -------------
[**page_email_notification_rules**](NotificationRuleAdminService.md#page_email_notification_rules) | **POST** /v1/admin/notification/rules/email/page | 
[**page_lark_webhook_notification_rules**](NotificationRuleAdminService.md#page_lark_webhook_notification_rules) | **POST** /v1/admin/notification/rules/lark-webhook/page | 
[**page_station_notification_rules**](NotificationRuleAdminService.md#page_station_notification_rules) | **POST** /v1/admin/notification/rules/station/page | 
[**page_tencent_sms_notification_rules**](NotificationRuleAdminService.md#page_tencent_sms_notification_rules) | **POST** /v1/admin/notification/rules/tencent-sms/page | 
[**update_notification_rule**](NotificationRuleAdminService.md#update_notification_rule) | **POST** /v1/admin/notification/rules/update | 



## page_email_notification_rules

> models::PageEmailNotificationRulesResp page_email_notification_rules(page_email_notification_rules_req)


分页查询邮件通道规则。

### Parameters


Name | Type | Description  | Required | Notes
------------- | ------------- | ------------- | ------------- | -------------
**page_email_notification_rules_req** | [**PageEmailNotificationRulesReq**](PageEmailNotificationRulesReq.md) |  | [required] |

### Return type

[**models::PageEmailNotificationRulesResp**](PageEmailNotificationRules_Resp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)


## page_lark_webhook_notification_rules

> models::PageLarkWebhookNotificationRulesResp page_lark_webhook_notification_rules(page_lark_webhook_notification_rules_req)


分页查询飞书通道规则。

### Parameters


Name | Type | Description  | Required | Notes
------------- | ------------- | ------------- | ------------- | -------------
**page_lark_webhook_notification_rules_req** | [**PageLarkWebhookNotificationRulesReq**](PageLarkWebhookNotificationRulesReq.md) |  | [required] |

### Return type

[**models::PageLarkWebhookNotificationRulesResp**](PageLarkWebhookNotificationRules_Resp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)


## page_station_notification_rules

> models::PageStationNotificationRulesResp page_station_notification_rules(page_station_notification_rules_req)


分页查询站内信通道规则。

### Parameters


Name | Type | Description  | Required | Notes
------------- | ------------- | ------------- | ------------- | -------------
**page_station_notification_rules_req** | [**PageStationNotificationRulesReq**](PageStationNotificationRulesReq.md) |  | [required] |

### Return type

[**models::PageStationNotificationRulesResp**](PageStationNotificationRules_Resp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)


## page_tencent_sms_notification_rules

> models::PageTencentSmsNotificationRulesResp page_tencent_sms_notification_rules(page_tencent_sms_notification_rules_req)


分页查询短信通道规则。

### Parameters


Name | Type | Description  | Required | Notes
------------- | ------------- | ------------- | ------------- | -------------
**page_tencent_sms_notification_rules_req** | [**PageTencentSmsNotificationRulesReq**](PageTencentSmsNotificationRulesReq.md) |  | [required] |

### Return type

[**models::PageTencentSmsNotificationRulesResp**](PageTencentSMSNotificationRules_Resp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)


## update_notification_rule

> serde_json::Value update_notification_rule(update_notification_rule_req)


更新通知规则启用状态。

### Parameters


Name | Type | Description  | Required | Notes
------------- | ------------- | ------------- | ------------- | -------------
**update_notification_rule_req** | [**UpdateNotificationRuleReq**](UpdateNotificationRuleReq.md) |  | [required] |

### Return type

[**serde_json::Value**](serde_json::Value.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

