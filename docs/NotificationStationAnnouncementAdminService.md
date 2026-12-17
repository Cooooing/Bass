# NotificationStationAnnouncementAdminService

All URIs are relative to *http://localhost*

|Method | HTTP request | Description|
|------------- | ------------- | -------------|
|[**createStationAnnouncement**](#createstationannouncement) | **POST** /v1/admin/notification/announcements/create | |
|[**pageStationAnnouncements**](#pagestationannouncements) | **POST** /v1/admin/notification/announcements/page | |

# **createStationAnnouncement**
> CreateStationAnnouncementResp createStationAnnouncement(createStationAnnouncementReq)

创建公告并提交立即或定时发送。

### Example

```typescript
import {
    NotificationStationAnnouncementAdminService,
    Configuration,
    CreateStationAnnouncementReq
} from '@bass/bff_bbs_admin-sdk-axios';

const configuration = new Configuration();
const apiInstance = new NotificationStationAnnouncementAdminService(configuration);

let createStationAnnouncementReq: CreateStationAnnouncementReq; //

const { status, data } = await apiInstance.createStationAnnouncement(
    createStationAnnouncementReq
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **createStationAnnouncementReq** | **CreateStationAnnouncementReq**|  | |


### Return type

**CreateStationAnnouncementResp**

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

# **pageStationAnnouncements**
> PageStationAnnouncementsResp pageStationAnnouncements(pageStationAnnouncementsReq)

分页查询站内信公告。

### Example

```typescript
import {
    NotificationStationAnnouncementAdminService,
    Configuration,
    PageStationAnnouncementsReq
} from '@bass/bff_bbs_admin-sdk-axios';

const configuration = new Configuration();
const apiInstance = new NotificationStationAnnouncementAdminService(configuration);

let pageStationAnnouncementsReq: PageStationAnnouncementsReq; //

const { status, data } = await apiInstance.pageStationAnnouncements(
    pageStationAnnouncementsReq
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **pageStationAnnouncementsReq** | **PageStationAnnouncementsReq**|  | |


### Return type

**PageStationAnnouncementsResp**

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

