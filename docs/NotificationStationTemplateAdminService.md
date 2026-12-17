# NotificationStationTemplateAdminService

All URIs are relative to *http://localhost*

|Method | HTTP request | Description|
|------------- | ------------- | -------------|
|[**pageStationTemplateVersions**](#pagestationtemplateversions) | **POST** /v1/admin/notification/templates/station/versions/page | |
|[**pageStationTemplates**](#pagestationtemplates) | **POST** /v1/admin/notification/templates/station/page | |
|[**updateStationTemplate**](#updatestationtemplate) | **POST** /v1/admin/notification/templates/station/update | |

# **pageStationTemplateVersions**
> PageStationTemplateVersionsResp pageStationTemplateVersions(pageStationTemplateVersionsReq)

分页查询站内信模板历史。

### Example

```typescript
import {
    NotificationStationTemplateAdminService,
    Configuration,
    PageStationTemplateVersionsReq
} from '@bass/bff_bbs_admin-sdk-axios';

const configuration = new Configuration();
const apiInstance = new NotificationStationTemplateAdminService(configuration);

let pageStationTemplateVersionsReq: PageStationTemplateVersionsReq; //

const { status, data } = await apiInstance.pageStationTemplateVersions(
    pageStationTemplateVersionsReq
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **pageStationTemplateVersionsReq** | **PageStationTemplateVersionsReq**|  | |


### Return type

**PageStationTemplateVersionsResp**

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

# **pageStationTemplates**
> PageStationTemplatesResp pageStationTemplates(pageStationTemplatesReq)

分页查询站内信模板。

### Example

```typescript
import {
    NotificationStationTemplateAdminService,
    Configuration,
    PageStationTemplatesReq
} from '@bass/bff_bbs_admin-sdk-axios';

const configuration = new Configuration();
const apiInstance = new NotificationStationTemplateAdminService(configuration);

let pageStationTemplatesReq: PageStationTemplatesReq; //

const { status, data } = await apiInstance.pageStationTemplates(
    pageStationTemplatesReq
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **pageStationTemplatesReq** | **PageStationTemplatesReq**|  | |


### Return type

**PageStationTemplatesResp**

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

# **updateStationTemplate**
> UpdateStationTemplateResp updateStationTemplate(updateStationTemplateReq)

更新站内信模板。

### Example

```typescript
import {
    NotificationStationTemplateAdminService,
    Configuration,
    UpdateStationTemplateReq
} from '@bass/bff_bbs_admin-sdk-axios';

const configuration = new Configuration();
const apiInstance = new NotificationStationTemplateAdminService(configuration);

let updateStationTemplateReq: UpdateStationTemplateReq; //

const { status, data } = await apiInstance.updateStationTemplate(
    updateStationTemplateReq
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **updateStationTemplateReq** | **UpdateStationTemplateReq**|  | |


### Return type

**UpdateStationTemplateResp**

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

