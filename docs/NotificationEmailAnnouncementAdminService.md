# \NotificationEmailAnnouncementAdminService

All URIs are relative to *http://localhost*

Method | HTTP request | Description
------------- | ------------- | -------------
[**create_email_announcement**](NotificationEmailAnnouncementAdminService.md#create_email_announcement) | **POST** /v1/admin/notification/email-announcements/create | 
[**page_email_announcements**](NotificationEmailAnnouncementAdminService.md#page_email_announcements) | **POST** /v1/admin/notification/email-announcements/page | 



## create_email_announcement

> models::CreateEmailAnnouncementResp create_email_announcement(create_email_announcement_req)


创建邮件公告并提交立即或定时发送。

### Parameters


Name | Type | Description  | Required | Notes
------------- | ------------- | ------------- | ------------- | -------------
**create_email_announcement_req** | [**CreateEmailAnnouncementReq**](CreateEmailAnnouncementReq.md) |  | [required] |

### Return type

[**models::CreateEmailAnnouncementResp**](CreateEmailAnnouncement_Resp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)


## page_email_announcements

> models::PageEmailAnnouncementsResp page_email_announcements(page_email_announcements_req)


分页查询邮件公告。

### Parameters


Name | Type | Description  | Required | Notes
------------- | ------------- | ------------- | ------------- | -------------
**page_email_announcements_req** | [**PageEmailAnnouncementsReq**](PageEmailAnnouncementsReq.md) |  | [required] |

### Return type

[**models::PageEmailAnnouncementsResp**](PageEmailAnnouncements_Resp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

