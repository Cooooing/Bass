# \NotificationStationTemplateAdminService

All URIs are relative to *http://localhost*

Method | HTTP request | Description
------------- | ------------- | -------------
[**page_station_template_versions**](NotificationStationTemplateAdminService.md#page_station_template_versions) | **POST** /v1/admin/notification/templates/station/versions/page | 
[**page_station_templates**](NotificationStationTemplateAdminService.md#page_station_templates) | **POST** /v1/admin/notification/templates/station/page | 
[**update_station_template**](NotificationStationTemplateAdminService.md#update_station_template) | **POST** /v1/admin/notification/templates/station/update | 



## page_station_template_versions

> models::PageStationTemplateVersionsResp page_station_template_versions(page_station_template_versions_req)


分页查询站内信模板历史。

### Parameters


Name | Type | Description  | Required | Notes
------------- | ------------- | ------------- | ------------- | -------------
**page_station_template_versions_req** | [**PageStationTemplateVersionsReq**](PageStationTemplateVersionsReq.md) |  | [required] |

### Return type

[**models::PageStationTemplateVersionsResp**](PageStationTemplateVersions_Resp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)


## page_station_templates

> models::PageStationTemplatesResp page_station_templates(page_station_templates_req)


分页查询站内信模板。

### Parameters


Name | Type | Description  | Required | Notes
------------- | ------------- | ------------- | ------------- | -------------
**page_station_templates_req** | [**PageStationTemplatesReq**](PageStationTemplatesReq.md) |  | [required] |

### Return type

[**models::PageStationTemplatesResp**](PageStationTemplates_Resp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)


## update_station_template

> models::UpdateStationTemplateResp update_station_template(update_station_template_req)


更新站内信模板。

### Parameters


Name | Type | Description  | Required | Notes
------------- | ------------- | ------------- | ------------- | -------------
**update_station_template_req** | [**UpdateStationTemplateReq**](UpdateStationTemplateReq.md) |  | [required] |

### Return type

[**models::UpdateStationTemplateResp**](UpdateStationTemplate_Resp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

