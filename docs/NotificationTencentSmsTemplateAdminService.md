# \NotificationTencentSmsTemplateAdminService

All URIs are relative to *http://localhost*

Method | HTTP request | Description
------------- | ------------- | -------------
[**page_tencent_sms_template_versions**](NotificationTencentSmsTemplateAdminService.md#page_tencent_sms_template_versions) | **POST** /v1/admin/notification/templates/tencent-sms/versions/page | 
[**page_tencent_sms_templates**](NotificationTencentSmsTemplateAdminService.md#page_tencent_sms_templates) | **POST** /v1/admin/notification/templates/tencent-sms/page | 
[**update_tencent_sms_template**](NotificationTencentSmsTemplateAdminService.md#update_tencent_sms_template) | **POST** /v1/admin/notification/templates/tencent-sms/update | 



## page_tencent_sms_template_versions

> models::PageTencentSmsTemplateVersionsResp page_tencent_sms_template_versions(page_tencent_sms_template_versions_req)


分页查询腾讯云短信模板历史。

### Parameters


Name | Type | Description  | Required | Notes
------------- | ------------- | ------------- | ------------- | -------------
**page_tencent_sms_template_versions_req** | [**PageTencentSmsTemplateVersionsReq**](PageTencentSmsTemplateVersionsReq.md) |  | [required] |

### Return type

[**models::PageTencentSmsTemplateVersionsResp**](PageTencentSMSTemplateVersions_Resp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)


## page_tencent_sms_templates

> models::PageTencentSmsTemplatesResp page_tencent_sms_templates(page_tencent_sms_templates_req)


分页查询腾讯云短信模板。

### Parameters


Name | Type | Description  | Required | Notes
------------- | ------------- | ------------- | ------------- | -------------
**page_tencent_sms_templates_req** | [**PageTencentSmsTemplatesReq**](PageTencentSmsTemplatesReq.md) |  | [required] |

### Return type

[**models::PageTencentSmsTemplatesResp**](PageTencentSMSTemplates_Resp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)


## update_tencent_sms_template

> models::UpdateTencentSmsTemplateResp update_tencent_sms_template(update_tencent_sms_template_req)


更新腾讯云短信模板。

### Parameters


Name | Type | Description  | Required | Notes
------------- | ------------- | ------------- | ------------- | -------------
**update_tencent_sms_template_req** | [**UpdateTencentSmsTemplateReq**](UpdateTencentSmsTemplateReq.md) |  | [required] |

### Return type

[**models::UpdateTencentSmsTemplateResp**](UpdateTencentSMSTemplate_Resp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

