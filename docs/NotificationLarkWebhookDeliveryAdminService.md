# \NotificationLarkWebhookDeliveryAdminService

All URIs are relative to *http://localhost*

Method | HTTP request | Description
------------- | ------------- | -------------
[**PageLarkWebhookDeliveries**](NotificationLarkWebhookDeliveryAdminService.md#PageLarkWebhookDeliveries) | **Post** /v1/admin/notification/deliveries/lark-webhook/page | 



## PageLarkWebhookDeliveries

> PageLarkWebhookDeliveriesResp PageLarkWebhookDeliveries(ctx).PageLarkWebhookDeliveriesReq(pageLarkWebhookDeliveriesReq).Execute()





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
	pageLarkWebhookDeliveriesReq := *openapiclient.NewPageLarkWebhookDeliveriesReq() // PageLarkWebhookDeliveriesReq | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NotificationLarkWebhookDeliveryAdminService.PageLarkWebhookDeliveries(context.Background()).PageLarkWebhookDeliveriesReq(pageLarkWebhookDeliveriesReq).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NotificationLarkWebhookDeliveryAdminService.PageLarkWebhookDeliveries``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PageLarkWebhookDeliveries`: PageLarkWebhookDeliveriesResp
	fmt.Fprintf(os.Stdout, "Response from `NotificationLarkWebhookDeliveryAdminService.PageLarkWebhookDeliveries`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiPageLarkWebhookDeliveriesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **pageLarkWebhookDeliveriesReq** | [**PageLarkWebhookDeliveriesReq**](PageLarkWebhookDeliveriesReq.md) |  | 

### Return type

[**PageLarkWebhookDeliveriesResp**](PageLarkWebhookDeliveriesResp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

