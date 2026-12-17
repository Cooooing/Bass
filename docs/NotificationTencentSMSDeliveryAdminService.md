# \NotificationTencentSMSDeliveryAdminService

All URIs are relative to *http://localhost*

Method | HTTP request | Description
------------- | ------------- | -------------
[**PageTencentSMSDeliveries**](NotificationTencentSMSDeliveryAdminService.md#PageTencentSMSDeliveries) | **Post** /v1/admin/notification/deliveries/tencent-sms/page | 



## PageTencentSMSDeliveries

> PageTencentSMSDeliveriesResp PageTencentSMSDeliveries(ctx).PageTencentSMSDeliveriesReq(pageTencentSMSDeliveriesReq).Execute()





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
	pageTencentSMSDeliveriesReq := *openapiclient.NewPageTencentSMSDeliveriesReq() // PageTencentSMSDeliveriesReq | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NotificationTencentSMSDeliveryAdminService.PageTencentSMSDeliveries(context.Background()).PageTencentSMSDeliveriesReq(pageTencentSMSDeliveriesReq).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NotificationTencentSMSDeliveryAdminService.PageTencentSMSDeliveries``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PageTencentSMSDeliveries`: PageTencentSMSDeliveriesResp
	fmt.Fprintf(os.Stdout, "Response from `NotificationTencentSMSDeliveryAdminService.PageTencentSMSDeliveries`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiPageTencentSMSDeliveriesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **pageTencentSMSDeliveriesReq** | [**PageTencentSMSDeliveriesReq**](PageTencentSMSDeliveriesReq.md) |  | 

### Return type

[**PageTencentSMSDeliveriesResp**](PageTencentSMSDeliveriesResp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

