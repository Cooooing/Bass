# NotificationEmailTemplateAdminService

All URIs are relative to *http://localhost*

|Method | HTTP request | Description|
|------------- | ------------- | -------------|
|[**pageEmailTemplateVersions**](#pageemailtemplateversions) | **POST** /v1/admin/notification/templates/email/versions/page | |
|[**pageEmailTemplates**](#pageemailtemplates) | **POST** /v1/admin/notification/templates/email/page | |
|[**updateEmailTemplate**](#updateemailtemplate) | **POST** /v1/admin/notification/templates/email/update | |

# **pageEmailTemplateVersions**
> PageEmailTemplateVersionsResp pageEmailTemplateVersions(pageEmailTemplateVersionsReq)

分页查询邮件模板历史。

### Example

```typescript
import {
    NotificationEmailTemplateAdminService,
    Configuration,
    PageEmailTemplateVersionsReq
} from '@bass/bff_bbs_admin-sdk-axios';

const configuration = new Configuration();
const apiInstance = new NotificationEmailTemplateAdminService(configuration);

let pageEmailTemplateVersionsReq: PageEmailTemplateVersionsReq; //

const { status, data } = await apiInstance.pageEmailTemplateVersions(
    pageEmailTemplateVersionsReq
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **pageEmailTemplateVersionsReq** | **PageEmailTemplateVersionsReq**|  | |


### Return type

**PageEmailTemplateVersionsResp**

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

# **pageEmailTemplates**
> PageEmailTemplatesResp pageEmailTemplates(pageEmailTemplatesReq)

分页查询邮件模板。

### Example

```typescript
import {
    NotificationEmailTemplateAdminService,
    Configuration,
    PageEmailTemplatesReq
} from '@bass/bff_bbs_admin-sdk-axios';

const configuration = new Configuration();
const apiInstance = new NotificationEmailTemplateAdminService(configuration);

let pageEmailTemplatesReq: PageEmailTemplatesReq; //

const { status, data } = await apiInstance.pageEmailTemplates(
    pageEmailTemplatesReq
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **pageEmailTemplatesReq** | **PageEmailTemplatesReq**|  | |


### Return type

**PageEmailTemplatesResp**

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

# **updateEmailTemplate**
> UpdateEmailTemplateResp updateEmailTemplate(updateEmailTemplateReq)

更新邮件模板。

### Example

```typescript
import {
    NotificationEmailTemplateAdminService,
    Configuration,
    UpdateEmailTemplateReq
} from '@bass/bff_bbs_admin-sdk-axios';

const configuration = new Configuration();
const apiInstance = new NotificationEmailTemplateAdminService(configuration);

let updateEmailTemplateReq: UpdateEmailTemplateReq; //

const { status, data } = await apiInstance.updateEmailTemplate(
    updateEmailTemplateReq
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **updateEmailTemplateReq** | **UpdateEmailTemplateReq**|  | |


### Return type

**UpdateEmailTemplateResp**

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

