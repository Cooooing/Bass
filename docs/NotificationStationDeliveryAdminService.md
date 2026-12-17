# \NotificationStationDeliveryAdminService

All URIs are relative to *http://localhost*

Method | HTTP request | Description
------------- | ------------- | -------------
[**PageStationDeliveries**](NotificationStationDeliveryAdminService.md#PageStationDeliveries) | **Post** /v1/admin/notification/deliveries/station/page | 



## PageStationDeliveries

> PageStationDeliveriesResp PageStationDeliveries(ctx).PageStationDeliveriesReq(pageStationDeliveriesReq).Execute()





### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID"
)

func main() {
	pageStationDeliveriesReq := *openapiclient.NewPageStationDeliveriesReq() // PageStationDeliveriesReq | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NotificationStationDeliveryAdminService.PageStationDeliveries(context.Background()).PageStationDeliveriesReq(pageStationDeliveriesReq).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NotificationStationDeliveryAdminService.PageStationDeliveries``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PageStationDeliveries`: PageStationDeliveriesResp
	fmt.Fprintf(os.Stdout, "Response from `NotificationStationDeliveryAdminService.PageStationDeliveries`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiPageStationDeliveriesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **pageStationDeliveriesReq** | [**PageStationDeliveriesReq**](PageStationDeliveriesReq.md) |  | 

### Return type

[**PageStationDeliveriesResp**](PageStationDeliveriesResp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

