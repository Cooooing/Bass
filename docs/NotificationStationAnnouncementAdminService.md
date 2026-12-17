# \NotificationStationAnnouncementAdminService

All URIs are relative to *http://localhost*

Method | HTTP request | Description
------------- | ------------- | -------------
[**create_station_announcement**](NotificationStationAnnouncementAdminService.md#create_station_announcement) | **POST** /v1/admin/notification/announcements/create | 
[**page_station_announcements**](NotificationStationAnnouncementAdminService.md#page_station_announcements) | **POST** /v1/admin/notification/announcements/page | 



## create_station_announcement

> models::CreateStationAnnouncementResp create_station_announcement(create_station_announcement_req)


创建公告并提交立即或定时发送。

### Parameters


Name | Type | Description  | Required | Notes
------------- | ------------- | ------------- | ------------- | -------------
**create_station_announcement_req** | [**CreateStationAnnouncementReq**](CreateStationAnnouncementReq.md) |  | [required] |

### Return type

[**models::CreateStationAnnouncementResp**](CreateStationAnnouncement_Resp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)


## page_station_announcements

> models::PageStationAnnouncementsResp page_station_announcements(page_station_announcements_req)


分页查询站内信公告。

### Parameters


Name | Type | Description  | Required | Notes
------------- | ------------- | ------------- | ------------- | -------------
**page_station_announcements_req** | [**PageStationAnnouncementsReq**](PageStationAnnouncementsReq.md) |  | [required] |

### Return type

[**models::PageStationAnnouncementsResp**](PageStationAnnouncements_Resp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

