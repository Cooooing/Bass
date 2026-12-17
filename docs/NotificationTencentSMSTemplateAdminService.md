# NotificationTencentSMSTemplateAdminService

All URIs are relative to *http://localhost*

|Method | HTTP request | Description|
|------------- | ------------- | -------------|
|[**pageTencentSMSTemplateVersions**](#pagetencentsmstemplateversions) | **POST** /v1/admin/notification/templates/tencent-sms/versions/page | |
|[**pageTencentSMSTemplates**](#pagetencentsmstemplates) | **POST** /v1/admin/notification/templates/tencent-sms/page | |
|[**updateTencentSMSTemplate**](#updatetencentsmstemplate) | **POST** /v1/admin/notification/templates/tencent-sms/update | |

# **pageTencentSMSTemplateVersions**
> PageTencentSMSTemplateVersionsResp pageTencentSMSTemplateVersions(pageTencentSMSTemplateVersionsReq)

分页查询腾讯云短信模板历史。

### Example

```typescript
import {
    NotificationTencentSMSTemplateAdminService,
    Configuration,
    PageTencentSMSTemplateVersionsReq
} from '@bass/bff_bbs_admin-sdk-axios';

const configuration = new Configuration();
const apiInstance = new NotificationTencentSMSTemplateAdminService(configuration);

let pageTencentSMSTemplateVersionsReq: PageTencentSMSTemplateVersionsReq; //

const { status, data } = await apiInstance.pageTencentSMSTemplateVersions(
    pageTencentSMSTemplateVersionsReq
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **pageTencentSMSTemplateVersionsReq** | **PageTencentSMSTemplateVersionsReq**|  | |


### Return type

**PageTencentSMSTemplateVersionsResp**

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

# **pageTencentSMSTemplates**
> PageTencentSMSTemplatesResp pageTencentSMSTemplates(pageTencentSMSTemplatesReq)

分页查询腾讯云短信模板。

### Example

```typescript
import {
    NotificationTencentSMSTemplateAdminService,
    Configuration,
    PageTencentSMSTemplatesReq
} from '@bass/bff_bbs_admin-sdk-axios';

const configuration = new Configuration();
const apiInstance = new NotificationTencentSMSTemplateAdminService(configuration);

let pageTencentSMSTemplatesReq: PageTencentSMSTemplatesReq; //

const { status, data } = await apiInstance.pageTencentSMSTemplates(
    pageTencentSMSTemplatesReq
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **pageTencentSMSTemplatesReq** | **PageTencentSMSTemplatesReq**|  | |


### Return type

**PageTencentSMSTemplatesResp**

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

# **updateTencentSMSTemplate**
> UpdateTencentSMSTemplateResp updateTencentSMSTemplate(updateTencentSMSTemplateReq)

更新腾讯云短信模板。

### Example

```typescript
import {
    NotificationTencentSMSTemplateAdminService,
    Configuration,
    UpdateTencentSMSTemplateReq
} from '@bass/bff_bbs_admin-sdk-axios';

const configuration = new Configuration();
const apiInstance = new NotificationTencentSMSTemplateAdminService(configuration);

let updateTencentSMSTemplateReq: UpdateTencentSMSTemplateReq; //

const { status, data } = await apiInstance.updateTencentSMSTemplate(
    updateTencentSMSTemplateReq
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **updateTencentSMSTemplateReq** | **UpdateTencentSMSTemplateReq**|  | |


### Return type

**UpdateTencentSMSTemplateResp**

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

