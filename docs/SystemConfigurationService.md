# \SystemConfigurationService

All URIs are relative to *http://localhost*

Method | HTTP request | Description
------------- | ------------- | -------------
[**get_business_configuration**](SystemConfigurationService.md#get_business_configuration) | **POST** /v1/admin/system/configuration | 



## get_business_configuration

> models::GetBusinessConfigurationResp get_business_configuration(body)


获取当前生效的管理端业务配置。

### Parameters


Name | Type | Description  | Required | Notes
------------- | ------------- | ------------- | ------------- | -------------
**body** | **serde_json::Value** |  | [required] |

### Return type

[**models::GetBusinessConfigurationResp**](GetBusinessConfiguration_Resp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

