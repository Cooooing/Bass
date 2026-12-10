# \AdminRbacApiService

All URIs are relative to *http://localhost*

Method | HTTP request | Description
------------- | ------------- | -------------
[**delete_apis**](AdminRbacApiService.md#delete_apis) | **POST** /v1/user/rbac/apis/delete | 
[**page_apis**](AdminRbacApiService.md#page_apis) | **POST** /v1/user/rbac/apis/page | 



## delete_apis

> serde_json::Value delete_apis(delete_apis_req)


删除停用的 API 目录项。

### Parameters


Name | Type | Description  | Required | Notes
------------- | ------------- | ------------- | ------------- | -------------
**delete_apis_req** | [**DeleteApisReq**](DeleteApisReq.md) |  | [required] |

### Return type

[**serde_json::Value**](serde_json::Value.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)


## page_apis

> models::PageApisResp page_apis(page_apis_req)


查询 BFF 注册的 API 目录。

### Parameters


Name | Type | Description  | Required | Notes
------------- | ------------- | ------------- | ------------- | -------------
**page_apis_req** | [**PageApisReq**](PageApisReq.md) |  | [required] |

### Return type

[**models::PageApisResp**](PageAPIs_Resp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

