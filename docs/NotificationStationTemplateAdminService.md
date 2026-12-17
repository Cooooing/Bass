# NotificationStationTemplateAdminService

All URIs are relative to *http://localhost*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**pageStationTemplateVersions**](NotificationStationTemplateAdminService.md#pagestationtemplateversions) | **POST** /v1/admin/notification/templates/station/versions/page |  |
| [**pageStationTemplates**](NotificationStationTemplateAdminService.md#pagestationtemplates) | **POST** /v1/admin/notification/templates/station/page |  |
| [**updateStationTemplate**](NotificationStationTemplateAdminService.md#updatestationtemplate) | **POST** /v1/admin/notification/templates/station/update |  |



## pageStationTemplateVersions

> PageStationTemplateVersionsResp pageStationTemplateVersions(pageStationTemplateVersionsReq)



分页查询站内信模板历史。

### Example

```ts
import {
  Configuration,
  NotificationStationTemplateAdminService,
} from '@bass/bff_bbs_admin-sdk-fetch';
import type { PageStationTemplateVersionsRequest } from '@bass/bff_bbs_admin-sdk-fetch';

async function example() {
  console.log("🚀 Testing @bass/bff_bbs_admin-sdk-fetch SDK...");
  const api = new NotificationStationTemplateAdminService();

  const body = {
    // PageStationTemplateVersionsReq
    pageStationTemplateVersionsReq: ...,
  } satisfies PageStationTemplateVersionsRequest;

  try {
    const data = await api.pageStationTemplateVersions(body);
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
| **pageStationTemplateVersionsReq** | [PageStationTemplateVersionsReq](PageStationTemplateVersionsReq.md) |  | |

### Return type

[**PageStationTemplateVersionsResp**](PageStationTemplateVersionsResp.md)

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


## pageStationTemplates

> PageStationTemplatesResp pageStationTemplates(pageStationTemplatesReq)



分页查询站内信模板。

### Example

```ts
import {
  Configuration,
  NotificationStationTemplateAdminService,
} from '@bass/bff_bbs_admin-sdk-fetch';
import type { PageStationTemplatesRequest } from '@bass/bff_bbs_admin-sdk-fetch';

async function example() {
  console.log("🚀 Testing @bass/bff_bbs_admin-sdk-fetch SDK...");
  const api = new NotificationStationTemplateAdminService();

  const body = {
    // PageStationTemplatesReq
    pageStationTemplatesReq: ...,
  } satisfies PageStationTemplatesRequest;

  try {
    const data = await api.pageStationTemplates(body);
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
| **pageStationTemplatesReq** | [PageStationTemplatesReq](PageStationTemplatesReq.md) |  | |

### Return type

[**PageStationTemplatesResp**](PageStationTemplatesResp.md)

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


## updateStationTemplate

> UpdateStationTemplateResp updateStationTemplate(updateStationTemplateReq)



更新站内信模板。

### Example

```ts
import {
  Configuration,
  NotificationStationTemplateAdminService,
} from '@bass/bff_bbs_admin-sdk-fetch';
import type { UpdateStationTemplateRequest } from '@bass/bff_bbs_admin-sdk-fetch';

async function example() {
  console.log("🚀 Testing @bass/bff_bbs_admin-sdk-fetch SDK...");
  const api = new NotificationStationTemplateAdminService();

  const body = {
    // UpdateStationTemplateReq
    updateStationTemplateReq: ...,
  } satisfies UpdateStationTemplateRequest;

  try {
    const data = await api.updateStationTemplate(body);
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
| **updateStationTemplateReq** | [UpdateStationTemplateReq](UpdateStationTemplateReq.md) |  | |

### Return type

[**UpdateStationTemplateResp**](UpdateStationTemplateResp.md)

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

