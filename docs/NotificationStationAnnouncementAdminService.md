# NotificationStationAnnouncementAdminService

All URIs are relative to *http://localhost*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**createStationAnnouncement**](NotificationStationAnnouncementAdminService.md#createstationannouncement) | **POST** /v1/admin/notification/announcements/create |  |
| [**pageStationAnnouncements**](NotificationStationAnnouncementAdminService.md#pagestationannouncements) | **POST** /v1/admin/notification/announcements/page |  |



## createStationAnnouncement

> CreateStationAnnouncementResp createStationAnnouncement(createStationAnnouncementReq)



创建公告并提交立即或定时发送。

### Example

```ts
import {
  Configuration,
  NotificationStationAnnouncementAdminService,
} from '@bass/bff_bbs_admin-sdk-fetch';
import type { CreateStationAnnouncementRequest } from '@bass/bff_bbs_admin-sdk-fetch';

async function example() {
  console.log("🚀 Testing @bass/bff_bbs_admin-sdk-fetch SDK...");
  const api = new NotificationStationAnnouncementAdminService();

  const body = {
    // CreateStationAnnouncementReq
    createStationAnnouncementReq: ...,
  } satisfies CreateStationAnnouncementRequest;

  try {
    const data = await api.createStationAnnouncement(body);
    console.log(data);
  } catch (error) {
    console.error(error);
  }
}

// Run the test
example().catch(console.error);
```

### Parameters


| Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **createStationAnnouncementReq** | [CreateStationAnnouncementReq](CreateStationAnnouncementReq.md) |  | |

### Return type

[**CreateStationAnnouncementResp**](CreateStationAnnouncementResp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: `application/json`
- **Accept**: `application/json`


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


## pageStationAnnouncements

> PageStationAnnouncementsResp pageStationAnnouncements(pageStationAnnouncementsReq)



分页查询站内信公告。

### Example

```ts
import {
  Configuration,
  NotificationStationAnnouncementAdminService,
} from '@bass/bff_bbs_admin-sdk-fetch';
import type { PageStationAnnouncementsRequest } from '@bass/bff_bbs_admin-sdk-fetch';

async function example() {
  console.log("🚀 Testing @bass/bff_bbs_admin-sdk-fetch SDK...");
  const api = new NotificationStationAnnouncementAdminService();

  const body = {
    // PageStationAnnouncementsReq
    pageStationAnnouncementsReq: ...,
  } satisfies PageStationAnnouncementsRequest;

  try {
    const data = await api.pageStationAnnouncements(body);
    console.log(data);
  } catch (error) {
    console.error(error);
  }
}

// Run the test
example().catch(console.error);
```

### Parameters


| Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **pageStationAnnouncementsReq** | [PageStationAnnouncementsReq](PageStationAnnouncementsReq.md) |  | |

### Return type

[**PageStationAnnouncementsResp**](PageStationAnnouncementsResp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: `application/json`
- **Accept**: `application/json`


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)

