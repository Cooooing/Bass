# \NotificationTencentSmsDeliveryAdminService

All URIs are relative to *http://localhost*

Method | HTTP request | Description
------------- | ------------- | -------------
[**page_tencent_sms_deliveries**](NotificationTencentSmsDeliveryAdminService.md#page_tencent_sms_deliveries) | **POST** /v1/admin/notification/deliveries/tencent-sms/page | 



## page_tencent_sms_deliveries

> models::PageTencentSmsDeliveriesResp page_tencent_sms_deliveries(page_tencent_sms_deliveries_req)


PageTencentSMSDeliveries returns a paginated SMS delivery list.

### Parameters


Name | Type | Description  | Required | Notes
------------- | ------------- | ------------- | ------------- | -------------
**page_tencent_sms_deliveries_req** | [**PageTencentSmsDeliveriesReq**](PageTencentSmsDeliveriesReq.md) |  | [required] |

### Return type

[**models::PageTencentSmsDeliveriesResp**](PageTencentSMSDeliveries_Resp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

