# \NotificationStationAnnouncementAdminService

All URIs are relative to *http://localhost*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CreateStationAnnouncement**](NotificationStationAnnouncementAdminService.md#CreateStationAnnouncement) | **Post** /v1/admin/notification/announcements/create | 
[**PageStationAnnouncements**](NotificationStationAnnouncementAdminService.md#PageStationAnnouncements) | **Post** /v1/admin/notification/announcements/page | 



## CreateStationAnnouncement

> CreateStationAnnouncementResp CreateStationAnnouncement(ctx).CreateStationAnnouncementReq(createStationAnnouncementReq).Execute()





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
	createStationAnnouncementReq := *openapiclient.NewCreateStationAnnouncementReq() // CreateStationAnnouncementReq | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NotificationStationAnnouncementAdminService.CreateStationAnnouncement(context.Background()).CreateStationAnnouncementReq(createStationAnnouncementReq).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NotificationStationAnnouncementAdminService.CreateStationAnnouncement``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateStationAnnouncement`: CreateStationAnnouncementResp
	fmt.Fprintf(os.Stdout, "Response from `NotificationStationAnnouncementAdminService.CreateStationAnnouncement`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiCreateStationAnnouncementRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **createStationAnnouncementReq** | [**CreateStationAnnouncementReq**](CreateStationAnnouncementReq.md) |  | 

### Return type

[**CreateStationAnnouncementResp**](CreateStationAnnouncementResp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## PageStationAnnouncements

> PageStationAnnouncementsResp PageStationAnnouncements(ctx).PageStationAnnouncementsReq(pageStationAnnouncementsReq).Execute()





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
	pageStationAnnouncementsReq := *openapiclient.NewPageStationAnnouncementsReq() // PageStationAnnouncementsReq | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.NotificationStationAnnouncementAdminService.PageStationAnnouncements(context.Background()).PageStationAnnouncementsReq(pageStationAnnouncementsReq).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NotificationStationAnnouncementAdminService.PageStationAnnouncements``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `PageStationAnnouncements`: PageStationAnnouncementsResp
	fmt.Fprintf(os.Stdout, "Response from `NotificationStationAnnouncementAdminService.PageStationAnnouncements`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiPageStationAnnouncementsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **pageStationAnnouncementsReq** | [**PageStationAnnouncementsReq**](PageStationAnnouncementsReq.md) |  | 

### Return type

[**PageStationAnnouncementsResp**](PageStationAnnouncementsResp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

