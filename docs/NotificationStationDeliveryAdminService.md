# \NotificationStationDeliveryAdminService

All URIs are relative to *http://localhost*

Method | HTTP request | Description
------------- | ------------- | -------------
[**page_station_deliveries**](NotificationStationDeliveryAdminService.md#page_station_deliveries) | **POST** /v1/admin/notification/deliveries/station/page | 



## page_station_deliveries

> models::PageStationDeliveriesResp page_station_deliveries(page_station_deliveries_req)


PageStationDeliveries returns a paginated station delivery list.

### Parameters


Name | Type | Description  | Required | Notes
------------- | ------------- | ------------- | ------------- | -------------
**page_station_deliveries_req** | [**PageStationDeliveriesReq**](PageStationDeliveriesReq.md) |  | [required] |

### Return type

[**models::PageStationDeliveriesResp**](PageStationDeliveries_Resp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

