# NotificationEmailAnnouncementAdminService

All URIs are relative to *http://localhost*

|Method | HTTP request | Description|
|------------- | ------------- | -------------|
|[**createEmailAnnouncement**](#createemailannouncement) | **POST** /v1/admin/notification/email-announcements/create | |
|[**pageEmailAnnouncements**](#pageemailannouncements) | **POST** /v1/admin/notification/email-announcements/page | |

# **createEmailAnnouncement**
> CreateEmailAnnouncementResp createEmailAnnouncement(createEmailAnnouncementReq)

创建邮件公告并提交立即或定时发送。

### Example

```typescript
import {
    NotificationEmailAnnouncementAdminService,
    Configuration,
    CreateEmailAnnouncementReq
} from '@bass/bff_bbs_admin-sdk-axios';

const configuration = new Configuration();
const apiInstance = new NotificationEmailAnnouncementAdminService(configuration);

let createEmailAnnouncementReq: CreateEmailAnnouncementReq; //

const { status, data } = await apiInstance.createEmailAnnouncement(
    createEmailAnnouncementReq
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **createEmailAnnouncementReq** | **CreateEmailAnnouncementReq**|  | |


### Return type

**CreateEmailAnnouncementResp**

### Authorization

No authorization required

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | OK |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **pageEmailAnnouncements**
> PageEmailAnnouncementsResp pageEmailAnnouncements(pageEmailAnnouncementsReq)

分页查询邮件公告。

### Example

```typescript
import {
    NotificationEmailAnnouncementAdminService,
    Configuration,
    PageEmailAnnouncementsReq
} from '@bass/bff_bbs_admin-sdk-axios';

const configuration = new Configuration();
const apiInstance = new NotificationEmailAnnouncementAdminService(configuration);

let pageEmailAnnouncementsReq: PageEmailAnnouncementsReq; //

const { status, data } = await apiInstance.pageEmailAnnouncements(
    pageEmailAnnouncementsReq
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **pageEmailAnnouncementsReq** | **PageEmailAnnouncementsReq**|  | |


### Return type

**PageEmailAnnouncementsResp**

### Authorization

No authorization required

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
|**200** | OK |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

