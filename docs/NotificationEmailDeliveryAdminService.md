# \NotificationEmailDeliveryAdminService

All URIs are relative to *http://localhost*

Method | HTTP request | Description
------------- | ------------- | -------------
[**PageEmailDeliveries**](NotificationEmailDeliveryAdminService.md#PageEmailDeliveries) | **Post** /v1/admin/notification/deliveries/email/page | 



## PageEmailDeliveries

> PageEmailDeliveriesResp PageEmailDeliveries(ctx).PageEmailDeliveriesReq(pageEmailDeliveriesReq).Execute()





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
	pageEmailDeliveriesReq := *openapiclient.NewPageEmailDeliveriesReq() // PageEmailDeliveriesReq | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NotificationEmailDeliveryAdminService.PageEmailDeliveries(context.Background()).PageEmailDeliveriesReq(pageEmailDeliveriesReq).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NotificationEmailDeliveryAdminService.PageEmailDeliveries``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PageEmailDeliveries`: PageEmailDeliveriesResp
	fmt.Fprintf(os.Stdout, "Response from `NotificationEmailDeliveryAdminService.PageEmailDeliveries`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiPageEmailDeliveriesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **pageEmailDeliveriesReq** | [**PageEmailDeliveriesReq**](PageEmailDeliveriesReq.md) |  | 

### Return type

[**PageEmailDeliveriesResp**](PageEmailDeliveriesResp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

