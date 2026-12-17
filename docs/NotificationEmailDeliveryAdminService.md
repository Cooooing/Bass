# \NotificationEmailDeliveryAdminService

All URIs are relative to *http://localhost*

Method | HTTP request | Description
------------- | ------------- | -------------
[**page_email_deliveries**](NotificationEmailDeliveryAdminService.md#page_email_deliveries) | **POST** /v1/admin/notification/deliveries/email/page | 



## page_email_deliveries

> models::PageEmailDeliveriesResp page_email_deliveries(page_email_deliveries_req)


PageEmailDeliveries returns a paginated email delivery list.

### Parameters


Name | Type | Description  | Required | Notes
------------- | ------------- | ------------- | ------------- | -------------
**page_email_deliveries_req** | [**PageEmailDeliveriesReq**](PageEmailDeliveriesReq.md) |  | [required] |

### Return type

[**models::PageEmailDeliveriesResp**](PageEmailDeliveries_Resp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

