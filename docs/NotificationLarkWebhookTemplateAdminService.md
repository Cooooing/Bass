# \NotificationLarkWebhookTemplateAdminService

All URIs are relative to *http://localhost*

Method | HTTP request | Description
------------- | ------------- | -------------
[**page_lark_webhook_template_versions**](NotificationLarkWebhookTemplateAdminService.md#page_lark_webhook_template_versions) | **POST** /v1/admin/notification/templates/lark-webhook/versions/page | 
[**page_lark_webhook_templates**](NotificationLarkWebhookTemplateAdminService.md#page_lark_webhook_templates) | **POST** /v1/admin/notification/templates/lark-webhook/page | 
[**update_lark_webhook_template**](NotificationLarkWebhookTemplateAdminService.md#update_lark_webhook_template) | **POST** /v1/admin/notification/templates/lark-webhook/update | 



## page_lark_webhook_template_versions

> models::PageLarkWebhookTemplateVersionsResp page_lark_webhook_template_versions(page_lark_webhook_template_versions_req)


分页查询 Lark webhook 模板历史。

### Parameters


Name | Type | Description  | Required | Notes
------------- | ------------- | ------------- | ------------- | -------------
**page_lark_webhook_template_versions_req** | [**PageLarkWebhookTemplateVersionsReq**](PageLarkWebhookTemplateVersionsReq.md) |  | [required] |

### Return type

[**models::PageLarkWebhookTemplateVersionsResp**](PageLarkWebhookTemplateVersions_Resp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)


## page_lark_webhook_templates

> models::PageLarkWebhookTemplatesResp page_lark_webhook_templates(page_lark_webhook_templates_req)


分页查询 Lark webhook 模板。

### Parameters


Name | Type | Description  | Required | Notes
------------- | ------------- | ------------- | ------------- | -------------
**page_lark_webhook_templates_req** | [**PageLarkWebhookTemplatesReq**](PageLarkWebhookTemplatesReq.md) |  | [required] |

### Return type

[**models::PageLarkWebhookTemplatesResp**](PageLarkWebhookTemplates_Resp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)


## update_lark_webhook_template

> models::UpdateLarkWebhookTemplateResp update_lark_webhook_template(update_lark_webhook_template_req)


更新 Lark webhook 模板。

### Parameters


Name | Type | Description  | Required | Notes
------------- | ------------- | ------------- | ------------- | -------------
**update_lark_webhook_template_req** | [**UpdateLarkWebhookTemplateReq**](UpdateLarkWebhookTemplateReq.md) |  | [required] |

### Return type

[**models::UpdateLarkWebhookTemplateResp**](UpdateLarkWebhookTemplate_Resp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

