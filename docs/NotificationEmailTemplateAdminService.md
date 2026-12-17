# NotificationEmailTemplateAdminService

All URIs are relative to *http://localhost*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**pageEmailTemplateVersions**](NotificationEmailTemplateAdminService.md#pageemailtemplateversions) | **POST** /v1/admin/notification/templates/email/versions/page |  |
| [**pageEmailTemplates**](NotificationEmailTemplateAdminService.md#pageemailtemplates) | **POST** /v1/admin/notification/templates/email/page |  |
| [**updateEmailTemplate**](NotificationEmailTemplateAdminService.md#updateemailtemplate) | **POST** /v1/admin/notification/templates/email/update |  |



## pageEmailTemplateVersions

> PageEmailTemplateVersionsResp pageEmailTemplateVersions(pageEmailTemplateVersionsReq)



分页查询邮件模板历史。

### Example

```ts
import {
  Configuration,
  NotificationEmailTemplateAdminService,
} from '@bass/bff_bbs_admin-sdk-fetch';
import type { PageEmailTemplateVersionsRequest } from '@bass/bff_bbs_admin-sdk-fetch';

async function example() {
  console.log("🚀 Testing @bass/bff_bbs_admin-sdk-fetch SDK...");
  const api = new NotificationEmailTemplateAdminService();

  const body = {
    // PageEmailTemplateVersionsReq
    pageEmailTemplateVersionsReq: ...,
  } satisfies PageEmailTemplateVersionsRequest;

  try {
    const data = await api.pageEmailTemplateVersions(body);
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
| **pageEmailTemplateVersionsReq** | [PageEmailTemplateVersionsReq](PageEmailTemplateVersionsReq.md) |  | |

### Return type

[**PageEmailTemplateVersionsResp**](PageEmailTemplateVersionsResp.md)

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


## pageEmailTemplates

> PageEmailTemplatesResp pageEmailTemplates(pageEmailTemplatesReq)



分页查询邮件模板。

### Example

```ts
import {
  Configuration,
  NotificationEmailTemplateAdminService,
} from '@bass/bff_bbs_admin-sdk-fetch';
import type { PageEmailTemplatesRequest } from '@bass/bff_bbs_admin-sdk-fetch';

async function example() {
  console.log("🚀 Testing @bass/bff_bbs_admin-sdk-fetch SDK...");
  const api = new NotificationEmailTemplateAdminService();

  const body = {
    // PageEmailTemplatesReq
    pageEmailTemplatesReq: ...,
  } satisfies PageEmailTemplatesRequest;

  try {
    const data = await api.pageEmailTemplates(body);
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
| **pageEmailTemplatesReq** | [PageEmailTemplatesReq](PageEmailTemplatesReq.md) |  | |

### Return type

[**PageEmailTemplatesResp**](PageEmailTemplatesResp.md)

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


## updateEmailTemplate

> UpdateEmailTemplateResp updateEmailTemplate(updateEmailTemplateReq)



更新邮件模板。

### Example

```ts
import {
  Configuration,
  NotificationEmailTemplateAdminService,
} from '@bass/bff_bbs_admin-sdk-fetch';
import type { UpdateEmailTemplateRequest } from '@bass/bff_bbs_admin-sdk-fetch';

async function example() {
  console.log("🚀 Testing @bass/bff_bbs_admin-sdk-fetch SDK...");
  const api = new NotificationEmailTemplateAdminService();

  const body = {
    // UpdateEmailTemplateReq
    updateEmailTemplateReq: ...,
  } satisfies UpdateEmailTemplateRequest;

  try {
    const data = await api.updateEmailTemplate(body);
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
| **updateEmailTemplateReq** | [UpdateEmailTemplateReq](UpdateEmailTemplateReq.md) |  | |

### Return type

[**UpdateEmailTemplateResp**](UpdateEmailTemplateResp.md)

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

