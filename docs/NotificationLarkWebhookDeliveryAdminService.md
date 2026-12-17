# \NotificationLarkWebhookDeliveryAdminService

All URIs are relative to *http://localhost*

Method | HTTP request | Description
------------- | ------------- | -------------
[**page_lark_webhook_deliveries**](NotificationLarkWebhookDeliveryAdminService.md#page_lark_webhook_deliveries) | **POST** /v1/admin/notification/deliveries/lark-webhook/page | 



## page_lark_webhook_deliveries

> models::PageLarkWebhookDeliveriesResp page_lark_webhook_deliveries(page_lark_webhook_deliveries_req)


PageLarkWebhookDeliveries returns a paginated Lark delivery list.

### Parameters


Name | Type | Description  | Required | Notes
------------- | ------------- | ------------- | ------------- | -------------
**page_lark_webhook_deliveries_req** | [**PageLarkWebhookDeliveriesReq**](PageLarkWebhookDeliveriesReq.md) |  | [required] |

### Return type

[**models::PageLarkWebhookDeliveriesResp**](PageLarkWebhookDeliveries_Resp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

