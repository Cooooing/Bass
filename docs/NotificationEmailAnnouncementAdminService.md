# NotificationEmailAnnouncementAdminService

All URIs are relative to *http://localhost*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**createEmailAnnouncement**](NotificationEmailAnnouncementAdminService.md#createemailannouncement) | **POST** /v1/admin/notification/email-announcements/create |  |
| [**pageEmailAnnouncements**](NotificationEmailAnnouncementAdminService.md#pageemailannouncements) | **POST** /v1/admin/notification/email-announcements/page |  |



## createEmailAnnouncement

> CreateEmailAnnouncementResp createEmailAnnouncement(createEmailAnnouncementReq)



创建邮件公告并提交立即或定时发送。

### Example

```ts
import {
  Configuration,
  NotificationEmailAnnouncementAdminService,
} from '@bass/bff_bbs_admin-sdk-fetch';
import type { CreateEmailAnnouncementRequest } from '@bass/bff_bbs_admin-sdk-fetch';

async function example() {
  console.log("🚀 Testing @bass/bff_bbs_admin-sdk-fetch SDK...");
  const api = new NotificationEmailAnnouncementAdminService();

  const body = {
    // CreateEmailAnnouncementReq
    createEmailAnnouncementReq: ...,
  } satisfies CreateEmailAnnouncementRequest;

  try {
    const data = await api.createEmailAnnouncement(body);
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
| **createEmailAnnouncementReq** | [CreateEmailAnnouncementReq](CreateEmailAnnouncementReq.md) |  | |

### Return type

[**CreateEmailAnnouncementResp**](CreateEmailAnnouncementResp.md)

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


## pageEmailAnnouncements

> PageEmailAnnouncementsResp pageEmailAnnouncements(pageEmailAnnouncementsReq)



分页查询邮件公告。

### Example

```ts
import {
  Configuration,
  NotificationEmailAnnouncementAdminService,
} from '@bass/bff_bbs_admin-sdk-fetch';
import type { PageEmailAnnouncementsRequest } from '@bass/bff_bbs_admin-sdk-fetch';

async function example() {
  console.log("🚀 Testing @bass/bff_bbs_admin-sdk-fetch SDK...");
  const api = new NotificationEmailAnnouncementAdminService();

  const body = {
    // PageEmailAnnouncementsReq
    pageEmailAnnouncementsReq: ...,
  } satisfies PageEmailAnnouncementsRequest;

  try {
    const data = await api.pageEmailAnnouncements(body);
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
| **pageEmailAnnouncementsReq** | [PageEmailAnnouncementsReq](PageEmailAnnouncementsReq.md) |  | |

### Return type

[**PageEmailAnnouncementsResp**](PageEmailAnnouncementsResp.md)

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

