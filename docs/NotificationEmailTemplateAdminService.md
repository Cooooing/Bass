# \NotificationEmailTemplateAdminService

All URIs are relative to *http://localhost*

Method | HTTP request | Description
------------- | ------------- | -------------
[**page_email_template_versions**](NotificationEmailTemplateAdminService.md#page_email_template_versions) | **POST** /v1/admin/notification/templates/email/versions/page | 
[**page_email_templates**](NotificationEmailTemplateAdminService.md#page_email_templates) | **POST** /v1/admin/notification/templates/email/page | 
[**update_email_template**](NotificationEmailTemplateAdminService.md#update_email_template) | **POST** /v1/admin/notification/templates/email/update | 



## page_email_template_versions

> models::PageEmailTemplateVersionsResp page_email_template_versions(page_email_template_versions_req)


分页查询邮件模板历史。

### Parameters


Name | Type | Description  | Required | Notes
------------- | ------------- | ------------- | ------------- | -------------
**page_email_template_versions_req** | [**PageEmailTemplateVersionsReq**](PageEmailTemplateVersionsReq.md) |  | [required] |

### Return type

[**models::PageEmailTemplateVersionsResp**](PageEmailTemplateVersions_Resp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)


## page_email_templates

> models::PageEmailTemplatesResp page_email_templates(page_email_templates_req)


分页查询邮件模板。

### Parameters


Name | Type | Description  | Required | Notes
------------- | ------------- | ------------- | ------------- | -------------
**page_email_templates_req** | [**PageEmailTemplatesReq**](PageEmailTemplatesReq.md) |  | [required] |

### Return type

[**models::PageEmailTemplatesResp**](PageEmailTemplates_Resp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)


## update_email_template

> models::UpdateEmailTemplateResp update_email_template(update_email_template_req)


更新邮件模板。

### Parameters


Name | Type | Description  | Required | Notes
------------- | ------------- | ------------- | ------------- | -------------
**update_email_template_req** | [**UpdateEmailTemplateReq**](UpdateEmailTemplateReq.md) |  | [required] |

### Return type

[**models::UpdateEmailTemplateResp**](UpdateEmailTemplate_Resp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

