# NotificationLarkWebhookTemplateAdminService

All URIs are relative to *http://localhost*

|Method | HTTP request | Description|
|------------- | ------------- | -------------|
|[**pageLarkWebhookTemplateVersions**](#pagelarkwebhooktemplateversions) | **POST** /v1/admin/notification/templates/lark-webhook/versions/page | |
|[**pageLarkWebhookTemplates**](#pagelarkwebhooktemplates) | **POST** /v1/admin/notification/templates/lark-webhook/page | |
|[**updateLarkWebhookTemplate**](#updatelarkwebhooktemplate) | **POST** /v1/admin/notification/templates/lark-webhook/update | |

# **pageLarkWebhookTemplateVersions**
> PageLarkWebhookTemplateVersionsResp pageLarkWebhookTemplateVersions(pageLarkWebhookTemplateVersionsReq)

分页查询 Lark webhook 模板历史。

### Example

```typescript
import {
    NotificationLarkWebhookTemplateAdminService,
    Configuration,
    PageLarkWebhookTemplateVersionsReq
} from '@bass/bff_bbs_admin-sdk-axios';

const configuration = new Configuration();
const apiInstance = new NotificationLarkWebhookTemplateAdminService(configuration);

let pageLarkWebhookTemplateVersionsReq: PageLarkWebhookTemplateVersionsReq; //

const { status, data } = await apiInstance.pageLarkWebhookTemplateVersions(
    pageLarkWebhookTemplateVersionsReq
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **pageLarkWebhookTemplateVersionsReq** | **PageLarkWebhookTemplateVersionsReq**|  | |


### Return type

**PageLarkWebhookTemplateVersionsResp**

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

# **pageLarkWebhookTemplates**
> PageLarkWebhookTemplatesResp pageLarkWebhookTemplates(pageLarkWebhookTemplatesReq)

分页查询 Lark webhook 模板。

### Example

```typescript
import {
    NotificationLarkWebhookTemplateAdminService,
    Configuration,
    PageLarkWebhookTemplatesReq
} from '@bass/bff_bbs_admin-sdk-axios';

const configuration = new Configuration();
const apiInstance = new NotificationLarkWebhookTemplateAdminService(configuration);

let pageLarkWebhookTemplatesReq: PageLarkWebhookTemplatesReq; //

const { status, data } = await apiInstance.pageLarkWebhookTemplates(
    pageLarkWebhookTemplatesReq
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **pageLarkWebhookTemplatesReq** | **PageLarkWebhookTemplatesReq**|  | |


### Return type

**PageLarkWebhookTemplatesResp**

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

# **updateLarkWebhookTemplate**
> UpdateLarkWebhookTemplateResp updateLarkWebhookTemplate(updateLarkWebhookTemplateReq)

更新 Lark webhook 模板。

### Example

```typescript
import {
    NotificationLarkWebhookTemplateAdminService,
    Configuration,
    UpdateLarkWebhookTemplateReq
} from '@bass/bff_bbs_admin-sdk-axios';

const configuration = new Configuration();
const apiInstance = new NotificationLarkWebhookTemplateAdminService(configuration);

let updateLarkWebhookTemplateReq: UpdateLarkWebhookTemplateReq; //

const { status, data } = await apiInstance.updateLarkWebhookTemplate(
    updateLarkWebhookTemplateReq
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **updateLarkWebhookTemplateReq** | **UpdateLarkWebhookTemplateReq**|  | |


### Return type

**UpdateLarkWebhookTemplateResp**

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

