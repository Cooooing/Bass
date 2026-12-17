# \NotificationRuleAdminService

All URIs are relative to *http://localhost*

Method | HTTP request | Description
------------- | ------------- | -------------
[**PageEmailNotificationRules**](NotificationRuleAdminService.md#PageEmailNotificationRules) | **Post** /v1/admin/notification/rules/email/page | 
[**PageLarkWebhookNotificationRules**](NotificationRuleAdminService.md#PageLarkWebhookNotificationRules) | **Post** /v1/admin/notification/rules/lark-webhook/page | 
[**PageStationNotificationRules**](NotificationRuleAdminService.md#PageStationNotificationRules) | **Post** /v1/admin/notification/rules/station/page | 
[**PageTencentSMSNotificationRules**](NotificationRuleAdminService.md#PageTencentSMSNotificationRules) | **Post** /v1/admin/notification/rules/tencent-sms/page | 
[**UpdateNotificationRule**](NotificationRuleAdminService.md#UpdateNotificationRule) | **Post** /v1/admin/notification/rules/update | 



## PageEmailNotificationRules

> PageEmailNotificationRulesResp PageEmailNotificationRules(ctx).PageEmailNotificationRulesReq(pageEmailNotificationRulesReq).Execute()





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
	pageEmailNotificationRulesReq := *openapiclient.NewPageEmailNotificationRulesReq() // PageEmailNotificationRulesReq | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NotificationRuleAdminService.PageEmailNotificationRules(context.Background()).PageEmailNotificationRulesReq(pageEmailNotificationRulesReq).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NotificationRuleAdminService.PageEmailNotificationRules``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PageEmailNotificationRules`: PageEmailNotificationRulesResp
	fmt.Fprintf(os.Stdout, "Response from `NotificationRuleAdminService.PageEmailNotificationRules`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiPageEmailNotificationRulesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **pageEmailNotificationRulesReq** | [**PageEmailNotificationRulesReq**](PageEmailNotificationRulesReq.md) |  | 

### Return type

[**PageEmailNotificationRulesResp**](PageEmailNotificationRulesResp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## PageLarkWebhookNotificationRules

> PageLarkWebhookNotificationRulesResp PageLarkWebhookNotificationRules(ctx).PageLarkWebhookNotificationRulesReq(pageLarkWebhookNotificationRulesReq).Execute()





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
	pageLarkWebhookNotificationRulesReq := *openapiclient.NewPageLarkWebhookNotificationRulesReq() // PageLarkWebhookNotificationRulesReq | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NotificationRuleAdminService.PageLarkWebhookNotificationRules(context.Background()).PageLarkWebhookNotificationRulesReq(pageLarkWebhookNotificationRulesReq).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NotificationRuleAdminService.PageLarkWebhookNotificationRules``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PageLarkWebhookNotificationRules`: PageLarkWebhookNotificationRulesResp
	fmt.Fprintf(os.Stdout, "Response from `NotificationRuleAdminService.PageLarkWebhookNotificationRules`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiPageLarkWebhookNotificationRulesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **pageLarkWebhookNotificationRulesReq** | [**PageLarkWebhookNotificationRulesReq**](PageLarkWebhookNotificationRulesReq.md) |  | 

### Return type

[**PageLarkWebhookNotificationRulesResp**](PageLarkWebhookNotificationRulesResp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## PageStationNotificationRules

> PageStationNotificationRulesResp PageStationNotificationRules(ctx).PageStationNotificationRulesReq(pageStationNotificationRulesReq).Execute()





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
	pageStationNotificationRulesReq := *openapiclient.NewPageStationNotificationRulesReq() // PageStationNotificationRulesReq | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NotificationRuleAdminService.PageStationNotificationRules(context.Background()).PageStationNotificationRulesReq(pageStationNotificationRulesReq).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NotificationRuleAdminService.PageStationNotificationRules``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PageStationNotificationRules`: PageStationNotificationRulesResp
	fmt.Fprintf(os.Stdout, "Response from `NotificationRuleAdminService.PageStationNotificationRules`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiPageStationNotificationRulesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **pageStationNotificationRulesReq** | [**PageStationNotificationRulesReq**](PageStationNotificationRulesReq.md) |  | 

### Return type

[**PageStationNotificationRulesResp**](PageStationNotificationRulesResp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## PageTencentSMSNotificationRules

> PageTencentSMSNotificationRulesResp PageTencentSMSNotificationRules(ctx).PageTencentSMSNotificationRulesReq(pageTencentSMSNotificationRulesReq).Execute()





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
	pageTencentSMSNotificationRulesReq := *openapiclient.NewPageTencentSMSNotificationRulesReq() // PageTencentSMSNotificationRulesReq | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NotificationRuleAdminService.PageTencentSMSNotificationRules(context.Background()).PageTencentSMSNotificationRulesReq(pageTencentSMSNotificationRulesReq).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NotificationRuleAdminService.PageTencentSMSNotificationRules``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PageTencentSMSNotificationRules`: PageTencentSMSNotificationRulesResp
	fmt.Fprintf(os.Stdout, "Response from `NotificationRuleAdminService.PageTencentSMSNotificationRules`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiPageTencentSMSNotificationRulesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **pageTencentSMSNotificationRulesReq** | [**PageTencentSMSNotificationRulesReq**](PageTencentSMSNotificationRulesReq.md) |  | 

### Return type

[**PageTencentSMSNotificationRulesResp**](PageTencentSMSNotificationRulesResp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## UpdateNotificationRule

> map[string]interface{} UpdateNotificationRule(ctx).UpdateNotificationRuleReq(updateNotificationRuleReq).Execute()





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
	updateNotificationRuleReq := *openapiclient.NewUpdateNotificationRuleReq() // UpdateNotificationRuleReq | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NotificationRuleAdminService.UpdateNotificationRule(context.Background()).UpdateNotificationRuleReq(updateNotificationRuleReq).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NotificationRuleAdminService.UpdateNotificationRule``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `UpdateNotificationRule`: map[string]interface{}
	fmt.Fprintf(os.Stdout, "Response from `NotificationRuleAdminService.UpdateNotificationRule`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiUpdateNotificationRuleRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **updateNotificationRuleReq** | [**UpdateNotificationRuleReq**](UpdateNotificationRuleReq.md) |  | 

### Return type

**map[string]interface{}**

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

