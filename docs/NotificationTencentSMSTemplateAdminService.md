# NotificationTencentSMSTemplateAdminService

All URIs are relative to *http://localhost*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**pageTencentSMSTemplateVersions**](NotificationTencentSMSTemplateAdminService.md#pagetencentsmstemplateversions) | **POST** /v1/admin/notification/templates/tencent-sms/versions/page |  |
| [**pageTencentSMSTemplates**](NotificationTencentSMSTemplateAdminService.md#pagetencentsmstemplates) | **POST** /v1/admin/notification/templates/tencent-sms/page |  |
| [**updateTencentSMSTemplate**](NotificationTencentSMSTemplateAdminService.md#updatetencentsmstemplate) | **POST** /v1/admin/notification/templates/tencent-sms/update |  |



## pageTencentSMSTemplateVersions

> PageTencentSMSTemplateVersionsResp pageTencentSMSTemplateVersions(pageTencentSMSTemplateVersionsReq)



分页查询腾讯云短信模板历史。

### Example

```ts
import {
  Configuration,
  NotificationTencentSMSTemplateAdminService,
} from '@bass/bff_bbs_admin-sdk-fetch';
import type { PageTencentSMSTemplateVersionsRequest } from '@bass/bff_bbs_admin-sdk-fetch';

async function example() {
  console.log("🚀 Testing @bass/bff_bbs_admin-sdk-fetch SDK...");
  const api = new NotificationTencentSMSTemplateAdminService();

  const body = {
    // PageTencentSMSTemplateVersionsReq
    pageTencentSMSTemplateVersionsReq: ...,
  } satisfies PageTencentSMSTemplateVersionsRequest;

  try {
    const data = await api.pageTencentSMSTemplateVersions(body);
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
| **pageTencentSMSTemplateVersionsReq** | [PageTencentSMSTemplateVersionsReq](PageTencentSMSTemplateVersionsReq.md) |  | |

### Return type

[**PageTencentSMSTemplateVersionsResp**](PageTencentSMSTemplateVersionsResp.md)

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


## pageTencentSMSTemplates

> PageTencentSMSTemplatesResp pageTencentSMSTemplates(pageTencentSMSTemplatesReq)



分页查询腾讯云短信模板。

### Example

```ts
import {
  Configuration,
  NotificationTencentSMSTemplateAdminService,
} from '@bass/bff_bbs_admin-sdk-fetch';
import type { PageTencentSMSTemplatesRequest } from '@bass/bff_bbs_admin-sdk-fetch';

async function example() {
  console.log("🚀 Testing @bass/bff_bbs_admin-sdk-fetch SDK...");
  const api = new NotificationTencentSMSTemplateAdminService();

  const body = {
    // PageTencentSMSTemplatesReq
    pageTencentSMSTemplatesReq: ...,
  } satisfies PageTencentSMSTemplatesRequest;

  try {
    const data = await api.pageTencentSMSTemplates(body);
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
| **pageTencentSMSTemplatesReq** | [PageTencentSMSTemplatesReq](PageTencentSMSTemplatesReq.md) |  | |

### Return type

[**PageTencentSMSTemplatesResp**](PageTencentSMSTemplatesResp.md)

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


## updateTencentSMSTemplate

> UpdateTencentSMSTemplateResp updateTencentSMSTemplate(updateTencentSMSTemplateReq)



更新腾讯云短信模板。

### Example

```ts
import {
  Configuration,
  NotificationTencentSMSTemplateAdminService,
} from '@bass/bff_bbs_admin-sdk-fetch';
import type { UpdateTencentSMSTemplateRequest } from '@bass/bff_bbs_admin-sdk-fetch';

async function example() {
  console.log("🚀 Testing @bass/bff_bbs_admin-sdk-fetch SDK...");
  const api = new NotificationTencentSMSTemplateAdminService();

  const body = {
    // UpdateTencentSMSTemplateReq
    updateTencentSMSTemplateReq: ...,
  } satisfies UpdateTencentSMSTemplateRequest;

  try {
    const data = await api.updateTencentSMSTemplate(body);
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
| **updateTencentSMSTemplateReq** | [UpdateTencentSMSTemplateReq](UpdateTencentSMSTemplateReq.md) |  | |

### Return type

[**UpdateTencentSMSTemplateResp**](UpdateTencentSMSTemplateResp.md)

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

