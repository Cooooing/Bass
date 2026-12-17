# NotificationRuleAdminService

All URIs are relative to *http://localhost*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**pageEmailNotificationRules**](NotificationRuleAdminService.md#pageemailnotificationrules) | **POST** /v1/admin/notification/rules/email/page |  |
| [**pageLarkWebhookNotificationRules**](NotificationRuleAdminService.md#pagelarkwebhooknotificationrules) | **POST** /v1/admin/notification/rules/lark-webhook/page |  |
| [**pageStationNotificationRules**](NotificationRuleAdminService.md#pagestationnotificationrules) | **POST** /v1/admin/notification/rules/station/page |  |
| [**pageTencentSMSNotificationRules**](NotificationRuleAdminService.md#pagetencentsmsnotificationrules) | **POST** /v1/admin/notification/rules/tencent-sms/page |  |
| [**updateNotificationRule**](NotificationRuleAdminService.md#updatenotificationrule) | **POST** /v1/admin/notification/rules/update |  |



## pageEmailNotificationRules

> PageEmailNotificationRulesResp pageEmailNotificationRules(pageEmailNotificationRulesReq)



分页查询邮件通道规则。

### Example

```ts
import {
  Configuration,
  NotificationRuleAdminService,
} from '@bass/bff_bbs_admin-sdk-fetch';
import type { PageEmailNotificationRulesRequest } from '@bass/bff_bbs_admin-sdk-fetch';

async function example() {
  console.log("🚀 Testing @bass/bff_bbs_admin-sdk-fetch SDK...");
  const api = new NotificationRuleAdminService();

  const body = {
    // PageEmailNotificationRulesReq
    pageEmailNotificationRulesReq: ...,
  } satisfies PageEmailNotificationRulesRequest;

  try {
    const data = await api.pageEmailNotificationRules(body);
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
| **pageEmailNotificationRulesReq** | [PageEmailNotificationRulesReq](PageEmailNotificationRulesReq.md) |  | |

### Return type

[**PageEmailNotificationRulesResp**](PageEmailNotificationRulesResp.md)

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


## pageLarkWebhookNotificationRules

> PageLarkWebhookNotificationRulesResp pageLarkWebhookNotificationRules(pageLarkWebhookNotificationRulesReq)



分页查询飞书通道规则。

### Example

```ts
import {
  Configuration,
  NotificationRuleAdminService,
} from '@bass/bff_bbs_admin-sdk-fetch';
import type { PageLarkWebhookNotificationRulesRequest } from '@bass/bff_bbs_admin-sdk-fetch';

async function example() {
  console.log("🚀 Testing @bass/bff_bbs_admin-sdk-fetch SDK...");
  const api = new NotificationRuleAdminService();

  const body = {
    // PageLarkWebhookNotificationRulesReq
    pageLarkWebhookNotificationRulesReq: ...,
  } satisfies PageLarkWebhookNotificationRulesRequest;

  try {
    const data = await api.pageLarkWebhookNotificationRules(body);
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
| **pageLarkWebhookNotificationRulesReq** | [PageLarkWebhookNotificationRulesReq](PageLarkWebhookNotificationRulesReq.md) |  | |

### Return type

[**PageLarkWebhookNotificationRulesResp**](PageLarkWebhookNotificationRulesResp.md)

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


## pageStationNotificationRules

> PageStationNotificationRulesResp pageStationNotificationRules(pageStationNotificationRulesReq)



分页查询站内信通道规则。

### Example

```ts
import {
  Configuration,
  NotificationRuleAdminService,
} from '@bass/bff_bbs_admin-sdk-fetch';
import type { PageStationNotificationRulesRequest } from '@bass/bff_bbs_admin-sdk-fetch';

async function example() {
  console.log("🚀 Testing @bass/bff_bbs_admin-sdk-fetch SDK...");
  const api = new NotificationRuleAdminService();

  const body = {
    // PageStationNotificationRulesReq
    pageStationNotificationRulesReq: ...,
  } satisfies PageStationNotificationRulesRequest;

  try {
    const data = await api.pageStationNotificationRules(body);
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
| **pageStationNotificationRulesReq** | [PageStationNotificationRulesReq](PageStationNotificationRulesReq.md) |  | |

### Return type

[**PageStationNotificationRulesResp**](PageStationNotificationRulesResp.md)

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


## pageTencentSMSNotificationRules

> PageTencentSMSNotificationRulesResp pageTencentSMSNotificationRules(pageTencentSMSNotificationRulesReq)



分页查询短信通道规则。

### Example

```ts
import {
  Configuration,
  NotificationRuleAdminService,
} from '@bass/bff_bbs_admin-sdk-fetch';
import type { PageTencentSMSNotificationRulesRequest } from '@bass/bff_bbs_admin-sdk-fetch';

async function example() {
  console.log("🚀 Testing @bass/bff_bbs_admin-sdk-fetch SDK...");
  const api = new NotificationRuleAdminService();

  const body = {
    // PageTencentSMSNotificationRulesReq
    pageTencentSMSNotificationRulesReq: ...,
  } satisfies PageTencentSMSNotificationRulesRequest;

  try {
    const data = await api.pageTencentSMSNotificationRules(body);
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
| **pageTencentSMSNotificationRulesReq** | [PageTencentSMSNotificationRulesReq](PageTencentSMSNotificationRulesReq.md) |  | |

### Return type

[**PageTencentSMSNotificationRulesResp**](PageTencentSMSNotificationRulesResp.md)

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


## updateNotificationRule

> object updateNotificationRule(updateNotificationRuleReq)



更新通知规则启用状态。

### Example

```ts
import {
  Configuration,
  NotificationRuleAdminService,
} from '@bass/bff_bbs_admin-sdk-fetch';
import type { UpdateNotificationRuleRequest } from '@bass/bff_bbs_admin-sdk-fetch';

async function example() {
  console.log("🚀 Testing @bass/bff_bbs_admin-sdk-fetch SDK...");
  const api = new NotificationRuleAdminService();

  const body = {
    // UpdateNotificationRuleReq
    updateNotificationRuleReq: ...,
  } satisfies UpdateNotificationRuleRequest;

  try {
    const data = await api.updateNotificationRule(body);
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
| **updateNotificationRuleReq** | [UpdateNotificationRuleReq](UpdateNotificationRuleReq.md) |  | |

### Return type

**object**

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

