# NotificationRuleAdminService

All URIs are relative to *http://localhost*

|Method | HTTP request | Description|
|------------- | ------------- | -------------|
|[**pageEmailNotificationRules**](#pageemailnotificationrules) | **POST** /v1/admin/notification/rules/email/page | |
|[**pageLarkWebhookNotificationRules**](#pagelarkwebhooknotificationrules) | **POST** /v1/admin/notification/rules/lark-webhook/page | |
|[**pageStationNotificationRules**](#pagestationnotificationrules) | **POST** /v1/admin/notification/rules/station/page | |
|[**pageTencentSMSNotificationRules**](#pagetencentsmsnotificationrules) | **POST** /v1/admin/notification/rules/tencent-sms/page | |
|[**updateNotificationRule**](#updatenotificationrule) | **POST** /v1/admin/notification/rules/update | |

# **pageEmailNotificationRules**
> PageEmailNotificationRulesResp pageEmailNotificationRules(pageEmailNotificationRulesReq)

分页查询邮件通道规则。

### Example

```typescript
import {
    NotificationRuleAdminService,
    Configuration,
    PageEmailNotificationRulesReq
} from '@bass/bff_bbs_admin-sdk-axios';

const configuration = new Configuration();
const apiInstance = new NotificationRuleAdminService(configuration);

let pageEmailNotificationRulesReq: PageEmailNotificationRulesReq; //

const { status, data } = await apiInstance.pageEmailNotificationRules(
    pageEmailNotificationRulesReq
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **pageEmailNotificationRulesReq** | **PageEmailNotificationRulesReq**|  | |


### Return type

**PageEmailNotificationRulesResp**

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

# **pageLarkWebhookNotificationRules**
> PageLarkWebhookNotificationRulesResp pageLarkWebhookNotificationRules(pageLarkWebhookNotificationRulesReq)

分页查询飞书通道规则。

### Example

```typescript
import {
    NotificationRuleAdminService,
    Configuration,
    PageLarkWebhookNotificationRulesReq
} from '@bass/bff_bbs_admin-sdk-axios';

const configuration = new Configuration();
const apiInstance = new NotificationRuleAdminService(configuration);

let pageLarkWebhookNotificationRulesReq: PageLarkWebhookNotificationRulesReq; //

const { status, data } = await apiInstance.pageLarkWebhookNotificationRules(
    pageLarkWebhookNotificationRulesReq
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **pageLarkWebhookNotificationRulesReq** | **PageLarkWebhookNotificationRulesReq**|  | |


### Return type

**PageLarkWebhookNotificationRulesResp**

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

# **pageStationNotificationRules**
> PageStationNotificationRulesResp pageStationNotificationRules(pageStationNotificationRulesReq)

分页查询站内信通道规则。

### Example

```typescript
import {
    NotificationRuleAdminService,
    Configuration,
    PageStationNotificationRulesReq
} from '@bass/bff_bbs_admin-sdk-axios';

const configuration = new Configuration();
const apiInstance = new NotificationRuleAdminService(configuration);

let pageStationNotificationRulesReq: PageStationNotificationRulesReq; //

const { status, data } = await apiInstance.pageStationNotificationRules(
    pageStationNotificationRulesReq
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **pageStationNotificationRulesReq** | **PageStationNotificationRulesReq**|  | |


### Return type

**PageStationNotificationRulesResp**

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

# **pageTencentSMSNotificationRules**
> PageTencentSMSNotificationRulesResp pageTencentSMSNotificationRules(pageTencentSMSNotificationRulesReq)

分页查询短信通道规则。

### Example

```typescript
import {
    NotificationRuleAdminService,
    Configuration,
    PageTencentSMSNotificationRulesReq
} from '@bass/bff_bbs_admin-sdk-axios';

const configuration = new Configuration();
const apiInstance = new NotificationRuleAdminService(configuration);

let pageTencentSMSNotificationRulesReq: PageTencentSMSNotificationRulesReq; //

const { status, data } = await apiInstance.pageTencentSMSNotificationRules(
    pageTencentSMSNotificationRulesReq
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **pageTencentSMSNotificationRulesReq** | **PageTencentSMSNotificationRulesReq**|  | |


### Return type

**PageTencentSMSNotificationRulesResp**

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

# **updateNotificationRule**
> object updateNotificationRule(updateNotificationRuleReq)

更新通知规则启用状态。

### Example

```typescript
import {
    NotificationRuleAdminService,
    Configuration,
    UpdateNotificationRuleReq
} from '@bass/bff_bbs_admin-sdk-axios';

const configuration = new Configuration();
const apiInstance = new NotificationRuleAdminService(configuration);

let updateNotificationRuleReq: UpdateNotificationRuleReq; //

const { status, data } = await apiInstance.updateNotificationRule(
    updateNotificationRuleReq
);
```

### Parameters

|Name | Type | Description  | Notes|
|------------- | ------------- | ------------- | -------------|
| **updateNotificationRuleReq** | **UpdateNotificationRuleReq**|  | |


### Return type

**object**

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

