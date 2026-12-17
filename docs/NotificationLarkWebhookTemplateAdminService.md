# NotificationLarkWebhookTemplateAdminService

All URIs are relative to *http://localhost*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**pageLarkWebhookTemplateVersions**](NotificationLarkWebhookTemplateAdminService.md#pagelarkwebhooktemplateversions) | **POST** /v1/admin/notification/templates/lark-webhook/versions/page |  |
| [**pageLarkWebhookTemplates**](NotificationLarkWebhookTemplateAdminService.md#pagelarkwebhooktemplates) | **POST** /v1/admin/notification/templates/lark-webhook/page |  |
| [**updateLarkWebhookTemplate**](NotificationLarkWebhookTemplateAdminService.md#updatelarkwebhooktemplate) | **POST** /v1/admin/notification/templates/lark-webhook/update |  |



## pageLarkWebhookTemplateVersions

> PageLarkWebhookTemplateVersionsResp pageLarkWebhookTemplateVersions(pageLarkWebhookTemplateVersionsReq)



分页查询 Lark webhook 模板历史。

### Example

```ts
import {
  Configuration,
  NotificationLarkWebhookTemplateAdminService,
} from '@bass/bff_bbs_admin-sdk-fetch';
import type { PageLarkWebhookTemplateVersionsRequest } from '@bass/bff_bbs_admin-sdk-fetch';

async function example() {
  console.log("🚀 Testing @bass/bff_bbs_admin-sdk-fetch SDK...");
  const api = new NotificationLarkWebhookTemplateAdminService();

  const body = {
    // PageLarkWebhookTemplateVersionsReq
    pageLarkWebhookTemplateVersionsReq: ...,
  } satisfies PageLarkWebhookTemplateVersionsRequest;

  try {
    const data = await api.pageLarkWebhookTemplateVersions(body);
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
| **pageLarkWebhookTemplateVersionsReq** | [PageLarkWebhookTemplateVersionsReq](PageLarkWebhookTemplateVersionsReq.md) |  | |

### Return type

[**PageLarkWebhookTemplateVersionsResp**](PageLarkWebhookTemplateVersionsResp.md)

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


## pageLarkWebhookTemplates

> PageLarkWebhookTemplatesResp pageLarkWebhookTemplates(pageLarkWebhookTemplatesReq)



分页查询 Lark webhook 模板。

### Example

```ts
import {
  Configuration,
  NotificationLarkWebhookTemplateAdminService,
} from '@bass/bff_bbs_admin-sdk-fetch';
import type { PageLarkWebhookTemplatesRequest } from '@bass/bff_bbs_admin-sdk-fetch';

async function example() {
  console.log("🚀 Testing @bass/bff_bbs_admin-sdk-fetch SDK...");
  const api = new NotificationLarkWebhookTemplateAdminService();

  const body = {
    // PageLarkWebhookTemplatesReq
    pageLarkWebhookTemplatesReq: ...,
  } satisfies PageLarkWebhookTemplatesRequest;

  try {
    const data = await api.pageLarkWebhookTemplates(body);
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
| **pageLarkWebhookTemplatesReq** | [PageLarkWebhookTemplatesReq](PageLarkWebhookTemplatesReq.md) |  | |

### Return type

[**PageLarkWebhookTemplatesResp**](PageLarkWebhookTemplatesResp.md)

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


## updateLarkWebhookTemplate

> UpdateLarkWebhookTemplateResp updateLarkWebhookTemplate(updateLarkWebhookTemplateReq)



更新 Lark webhook 模板。

### Example

```ts
import {
  Configuration,
  NotificationLarkWebhookTemplateAdminService,
} from '@bass/bff_bbs_admin-sdk-fetch';
import type { UpdateLarkWebhookTemplateRequest } from '@bass/bff_bbs_admin-sdk-fetch';

async function example() {
  console.log("🚀 Testing @bass/bff_bbs_admin-sdk-fetch SDK...");
  const api = new NotificationLarkWebhookTemplateAdminService();

  const body = {
    // UpdateLarkWebhookTemplateReq
    updateLarkWebhookTemplateReq: ...,
  } satisfies UpdateLarkWebhookTemplateRequest;

  try {
    const data = await api.updateLarkWebhookTemplate(body);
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
| **updateLarkWebhookTemplateReq** | [UpdateLarkWebhookTemplateReq](UpdateLarkWebhookTemplateReq.md) |  | |

### Return type

[**UpdateLarkWebhookTemplateResp**](UpdateLarkWebhookTemplateResp.md)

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

