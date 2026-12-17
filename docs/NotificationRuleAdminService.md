# NotificationRuleAdminService

All URIs are relative to *http://localhost*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**pageEmailNotificationRules**](NotificationRuleAdminService.md#pageEmailNotificationRules) | **POST** /v1/admin/notification/rules/email/page |  |
| [**pageEmailNotificationRulesWithHttpInfo**](NotificationRuleAdminService.md#pageEmailNotificationRulesWithHttpInfo) | **POST** /v1/admin/notification/rules/email/page |  |
| [**pageLarkWebhookNotificationRules**](NotificationRuleAdminService.md#pageLarkWebhookNotificationRules) | **POST** /v1/admin/notification/rules/lark-webhook/page |  |
| [**pageLarkWebhookNotificationRulesWithHttpInfo**](NotificationRuleAdminService.md#pageLarkWebhookNotificationRulesWithHttpInfo) | **POST** /v1/admin/notification/rules/lark-webhook/page |  |
| [**pageStationNotificationRules**](NotificationRuleAdminService.md#pageStationNotificationRules) | **POST** /v1/admin/notification/rules/station/page |  |
| [**pageStationNotificationRulesWithHttpInfo**](NotificationRuleAdminService.md#pageStationNotificationRulesWithHttpInfo) | **POST** /v1/admin/notification/rules/station/page |  |
| [**pageTencentSMSNotificationRules**](NotificationRuleAdminService.md#pageTencentSMSNotificationRules) | **POST** /v1/admin/notification/rules/tencent-sms/page |  |
| [**pageTencentSMSNotificationRulesWithHttpInfo**](NotificationRuleAdminService.md#pageTencentSMSNotificationRulesWithHttpInfo) | **POST** /v1/admin/notification/rules/tencent-sms/page |  |
| [**updateNotificationRule**](NotificationRuleAdminService.md#updateNotificationRule) | **POST** /v1/admin/notification/rules/update |  |
| [**updateNotificationRuleWithHttpInfo**](NotificationRuleAdminService.md#updateNotificationRuleWithHttpInfo) | **POST** /v1/admin/notification/rules/update |  |



## pageEmailNotificationRules

> PageEmailNotificationRulesResp pageEmailNotificationRules(pageEmailNotificationRulesRequest)



分页查询邮件通道规则。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.NotificationRuleAdminService;
import com.bass.bbs.api.NotificationRuleAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        NotificationRuleAdminService apiInstance = new NotificationRuleAdminService(defaultClient);
        PageEmailNotificationRulesReq pageEmailNotificationRulesReq = new PageEmailNotificationRulesReq(); // PageEmailNotificationRulesReq | 
        try {
            APIpageEmailNotificationRulesRequest request = APIpageEmailNotificationRulesRequest.newBuilder()
                .pageEmailNotificationRulesReq(pageEmailNotificationRulesReq)
                .build();
            PageEmailNotificationRulesResp result = apiInstance.pageEmailNotificationRules(request);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling NotificationRuleAdminService#pageEmailNotificationRules");
            System.err.println("Status code: " + e.getCode());
            System.err.println("Reason: " + e.getResponseBody());
            System.err.println("Response headers: " + e.getResponseHeaders());
            e.printStackTrace();
        }
    }
}
```

### Parameters

|    Name      |    Type       | Description   |     Notes    |
|------------- | ------------- | ------------- | -------------|
| pageEmailNotificationRulesRequest | [**APIpageEmailNotificationRulesRequest**](NotificationRuleAdminService.md#APIpageEmailNotificationRulesRequest)|-|-|

### Return type

[**PageEmailNotificationRulesResp**](PageEmailNotificationRulesResp.md)


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

## pageEmailNotificationRulesWithHttpInfo

> ApiResponse<PageEmailNotificationRulesResp> pageEmailNotificationRulesWithHttpInfo(pageEmailNotificationRulesRequest)



分页查询邮件通道规则。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.ApiResponse;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.NotificationRuleAdminService;
import com.bass.bbs.api.NotificationRuleAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        NotificationRuleAdminService apiInstance = new NotificationRuleAdminService(defaultClient);
        PageEmailNotificationRulesReq pageEmailNotificationRulesReq = new PageEmailNotificationRulesReq(); // PageEmailNotificationRulesReq | 
        try {
            APIpageEmailNotificationRulesRequest request = APIpageEmailNotificationRulesRequest.newBuilder()
                .pageEmailNotificationRulesReq(pageEmailNotificationRulesReq)
                .build();
            ApiResponse<PageEmailNotificationRulesResp> response = apiInstance.pageEmailNotificationRulesWithHttpInfo(request);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling NotificationRuleAdminService#pageEmailNotificationRules");
            System.err.println("Status code: " + e.getCode());
            System.err.println("Response headers: " + e.getResponseHeaders());
            System.err.println("Reason: " + e.getResponseBody());
            e.printStackTrace();
        }
    }
}
```

### Parameters

|    Name      |    Type       | Description   |     Notes    |
|------------- | ------------- | ------------- | -------------|
| pageEmailNotificationRulesRequest | [**APIpageEmailNotificationRulesRequest**](NotificationRuleAdminService.md#APIpageEmailNotificationRulesRequest)|-|-|

### Return type

ApiResponse<[**PageEmailNotificationRulesResp**](PageEmailNotificationRulesResp.md)>


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |


<a id="APIpageEmailNotificationRulesRequest"></a>
## APIpageEmailNotificationRulesRequest
### Properties

|     Name      |    Type       | Description   |     Notes    |
| ------------- | ------------- | ------------- | -------------|
| **pageEmailNotificationRulesReq** | [**PageEmailNotificationRulesReq**](PageEmailNotificationRulesReq.md) |  | |



## pageLarkWebhookNotificationRules

> PageLarkWebhookNotificationRulesResp pageLarkWebhookNotificationRules(pageLarkWebhookNotificationRulesRequest)



分页查询飞书通道规则。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.NotificationRuleAdminService;
import com.bass.bbs.api.NotificationRuleAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        NotificationRuleAdminService apiInstance = new NotificationRuleAdminService(defaultClient);
        PageLarkWebhookNotificationRulesReq pageLarkWebhookNotificationRulesReq = new PageLarkWebhookNotificationRulesReq(); // PageLarkWebhookNotificationRulesReq | 
        try {
            APIpageLarkWebhookNotificationRulesRequest request = APIpageLarkWebhookNotificationRulesRequest.newBuilder()
                .pageLarkWebhookNotificationRulesReq(pageLarkWebhookNotificationRulesReq)
                .build();
            PageLarkWebhookNotificationRulesResp result = apiInstance.pageLarkWebhookNotificationRules(request);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling NotificationRuleAdminService#pageLarkWebhookNotificationRules");
            System.err.println("Status code: " + e.getCode());
            System.err.println("Reason: " + e.getResponseBody());
            System.err.println("Response headers: " + e.getResponseHeaders());
            e.printStackTrace();
        }
    }
}
```

### Parameters

|    Name      |    Type       | Description   |     Notes    |
|------------- | ------------- | ------------- | -------------|
| pageLarkWebhookNotificationRulesRequest | [**APIpageLarkWebhookNotificationRulesRequest**](NotificationRuleAdminService.md#APIpageLarkWebhookNotificationRulesRequest)|-|-|

### Return type

[**PageLarkWebhookNotificationRulesResp**](PageLarkWebhookNotificationRulesResp.md)


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

## pageLarkWebhookNotificationRulesWithHttpInfo

> ApiResponse<PageLarkWebhookNotificationRulesResp> pageLarkWebhookNotificationRulesWithHttpInfo(pageLarkWebhookNotificationRulesRequest)



分页查询飞书通道规则。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.ApiResponse;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.NotificationRuleAdminService;
import com.bass.bbs.api.NotificationRuleAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        NotificationRuleAdminService apiInstance = new NotificationRuleAdminService(defaultClient);
        PageLarkWebhookNotificationRulesReq pageLarkWebhookNotificationRulesReq = new PageLarkWebhookNotificationRulesReq(); // PageLarkWebhookNotificationRulesReq | 
        try {
            APIpageLarkWebhookNotificationRulesRequest request = APIpageLarkWebhookNotificationRulesRequest.newBuilder()
                .pageLarkWebhookNotificationRulesReq(pageLarkWebhookNotificationRulesReq)
                .build();
            ApiResponse<PageLarkWebhookNotificationRulesResp> response = apiInstance.pageLarkWebhookNotificationRulesWithHttpInfo(request);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling NotificationRuleAdminService#pageLarkWebhookNotificationRules");
            System.err.println("Status code: " + e.getCode());
            System.err.println("Response headers: " + e.getResponseHeaders());
            System.err.println("Reason: " + e.getResponseBody());
            e.printStackTrace();
        }
    }
}
```

### Parameters

|    Name      |    Type       | Description   |     Notes    |
|------------- | ------------- | ------------- | -------------|
| pageLarkWebhookNotificationRulesRequest | [**APIpageLarkWebhookNotificationRulesRequest**](NotificationRuleAdminService.md#APIpageLarkWebhookNotificationRulesRequest)|-|-|

### Return type

ApiResponse<[**PageLarkWebhookNotificationRulesResp**](PageLarkWebhookNotificationRulesResp.md)>


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |


<a id="APIpageLarkWebhookNotificationRulesRequest"></a>
## APIpageLarkWebhookNotificationRulesRequest
### Properties

|     Name      |    Type       | Description   |     Notes    |
| ------------- | ------------- | ------------- | -------------|
| **pageLarkWebhookNotificationRulesReq** | [**PageLarkWebhookNotificationRulesReq**](PageLarkWebhookNotificationRulesReq.md) |  | |



## pageStationNotificationRules

> PageStationNotificationRulesResp pageStationNotificationRules(pageStationNotificationRulesRequest)



分页查询站内信通道规则。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.NotificationRuleAdminService;
import com.bass.bbs.api.NotificationRuleAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        NotificationRuleAdminService apiInstance = new NotificationRuleAdminService(defaultClient);
        PageStationNotificationRulesReq pageStationNotificationRulesReq = new PageStationNotificationRulesReq(); // PageStationNotificationRulesReq | 
        try {
            APIpageStationNotificationRulesRequest request = APIpageStationNotificationRulesRequest.newBuilder()
                .pageStationNotificationRulesReq(pageStationNotificationRulesReq)
                .build();
            PageStationNotificationRulesResp result = apiInstance.pageStationNotificationRules(request);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling NotificationRuleAdminService#pageStationNotificationRules");
            System.err.println("Status code: " + e.getCode());
            System.err.println("Reason: " + e.getResponseBody());
            System.err.println("Response headers: " + e.getResponseHeaders());
            e.printStackTrace();
        }
    }
}
```

### Parameters

|    Name      |    Type       | Description   |     Notes    |
|------------- | ------------- | ------------- | -------------|
| pageStationNotificationRulesRequest | [**APIpageStationNotificationRulesRequest**](NotificationRuleAdminService.md#APIpageStationNotificationRulesRequest)|-|-|

### Return type

[**PageStationNotificationRulesResp**](PageStationNotificationRulesResp.md)


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

## pageStationNotificationRulesWithHttpInfo

> ApiResponse<PageStationNotificationRulesResp> pageStationNotificationRulesWithHttpInfo(pageStationNotificationRulesRequest)



分页查询站内信通道规则。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.ApiResponse;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.NotificationRuleAdminService;
import com.bass.bbs.api.NotificationRuleAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        NotificationRuleAdminService apiInstance = new NotificationRuleAdminService(defaultClient);
        PageStationNotificationRulesReq pageStationNotificationRulesReq = new PageStationNotificationRulesReq(); // PageStationNotificationRulesReq | 
        try {
            APIpageStationNotificationRulesRequest request = APIpageStationNotificationRulesRequest.newBuilder()
                .pageStationNotificationRulesReq(pageStationNotificationRulesReq)
                .build();
            ApiResponse<PageStationNotificationRulesResp> response = apiInstance.pageStationNotificationRulesWithHttpInfo(request);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling NotificationRuleAdminService#pageStationNotificationRules");
            System.err.println("Status code: " + e.getCode());
            System.err.println("Response headers: " + e.getResponseHeaders());
            System.err.println("Reason: " + e.getResponseBody());
            e.printStackTrace();
        }
    }
}
```

### Parameters

|    Name      |    Type       | Description   |     Notes    |
|------------- | ------------- | ------------- | -------------|
| pageStationNotificationRulesRequest | [**APIpageStationNotificationRulesRequest**](NotificationRuleAdminService.md#APIpageStationNotificationRulesRequest)|-|-|

### Return type

ApiResponse<[**PageStationNotificationRulesResp**](PageStationNotificationRulesResp.md)>


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |


<a id="APIpageStationNotificationRulesRequest"></a>
## APIpageStationNotificationRulesRequest
### Properties

|     Name      |    Type       | Description   |     Notes    |
| ------------- | ------------- | ------------- | -------------|
| **pageStationNotificationRulesReq** | [**PageStationNotificationRulesReq**](PageStationNotificationRulesReq.md) |  | |



## pageTencentSMSNotificationRules

> PageTencentSMSNotificationRulesResp pageTencentSMSNotificationRules(pageTencentSMSNotificationRulesRequest)



分页查询短信通道规则。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.NotificationRuleAdminService;
import com.bass.bbs.api.NotificationRuleAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        NotificationRuleAdminService apiInstance = new NotificationRuleAdminService(defaultClient);
        PageTencentSMSNotificationRulesReq pageTencentSMSNotificationRulesReq = new PageTencentSMSNotificationRulesReq(); // PageTencentSMSNotificationRulesReq | 
        try {
            APIpageTencentSMSNotificationRulesRequest request = APIpageTencentSMSNotificationRulesRequest.newBuilder()
                .pageTencentSMSNotificationRulesReq(pageTencentSMSNotificationRulesReq)
                .build();
            PageTencentSMSNotificationRulesResp result = apiInstance.pageTencentSMSNotificationRules(request);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling NotificationRuleAdminService#pageTencentSMSNotificationRules");
            System.err.println("Status code: " + e.getCode());
            System.err.println("Reason: " + e.getResponseBody());
            System.err.println("Response headers: " + e.getResponseHeaders());
            e.printStackTrace();
        }
    }
}
```

### Parameters

|    Name      |    Type       | Description   |     Notes    |
|------------- | ------------- | ------------- | -------------|
| pageTencentSMSNotificationRulesRequest | [**APIpageTencentSMSNotificationRulesRequest**](NotificationRuleAdminService.md#APIpageTencentSMSNotificationRulesRequest)|-|-|

### Return type

[**PageTencentSMSNotificationRulesResp**](PageTencentSMSNotificationRulesResp.md)


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

## pageTencentSMSNotificationRulesWithHttpInfo

> ApiResponse<PageTencentSMSNotificationRulesResp> pageTencentSMSNotificationRulesWithHttpInfo(pageTencentSMSNotificationRulesRequest)



分页查询短信通道规则。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.ApiResponse;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.NotificationRuleAdminService;
import com.bass.bbs.api.NotificationRuleAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        NotificationRuleAdminService apiInstance = new NotificationRuleAdminService(defaultClient);
        PageTencentSMSNotificationRulesReq pageTencentSMSNotificationRulesReq = new PageTencentSMSNotificationRulesReq(); // PageTencentSMSNotificationRulesReq | 
        try {
            APIpageTencentSMSNotificationRulesRequest request = APIpageTencentSMSNotificationRulesRequest.newBuilder()
                .pageTencentSMSNotificationRulesReq(pageTencentSMSNotificationRulesReq)
                .build();
            ApiResponse<PageTencentSMSNotificationRulesResp> response = apiInstance.pageTencentSMSNotificationRulesWithHttpInfo(request);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling NotificationRuleAdminService#pageTencentSMSNotificationRules");
            System.err.println("Status code: " + e.getCode());
            System.err.println("Response headers: " + e.getResponseHeaders());
            System.err.println("Reason: " + e.getResponseBody());
            e.printStackTrace();
        }
    }
}
```

### Parameters

|    Name      |    Type       | Description   |     Notes    |
|------------- | ------------- | ------------- | -------------|
| pageTencentSMSNotificationRulesRequest | [**APIpageTencentSMSNotificationRulesRequest**](NotificationRuleAdminService.md#APIpageTencentSMSNotificationRulesRequest)|-|-|

### Return type

ApiResponse<[**PageTencentSMSNotificationRulesResp**](PageTencentSMSNotificationRulesResp.md)>


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |


<a id="APIpageTencentSMSNotificationRulesRequest"></a>
## APIpageTencentSMSNotificationRulesRequest
### Properties

|     Name      |    Type       | Description   |     Notes    |
| ------------- | ------------- | ------------- | -------------|
| **pageTencentSMSNotificationRulesReq** | [**PageTencentSMSNotificationRulesReq**](PageTencentSMSNotificationRulesReq.md) |  | |



## updateNotificationRule

> Object updateNotificationRule(updateNotificationRuleRequest)



更新通知规则启用状态。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.NotificationRuleAdminService;
import com.bass.bbs.api.NotificationRuleAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        NotificationRuleAdminService apiInstance = new NotificationRuleAdminService(defaultClient);
        UpdateNotificationRuleReq updateNotificationRuleReq = new UpdateNotificationRuleReq(); // UpdateNotificationRuleReq | 
        try {
            APIupdateNotificationRuleRequest request = APIupdateNotificationRuleRequest.newBuilder()
                .updateNotificationRuleReq(updateNotificationRuleReq)
                .build();
            Object result = apiInstance.updateNotificationRule(request);
            System.out.println(result);
        } catch (ApiException e) {
            System.err.println("Exception when calling NotificationRuleAdminService#updateNotificationRule");
            System.err.println("Status code: " + e.getCode());
            System.err.println("Reason: " + e.getResponseBody());
            System.err.println("Response headers: " + e.getResponseHeaders());
            e.printStackTrace();
        }
    }
}
```

### Parameters

|    Name      |    Type       | Description   |     Notes    |
|------------- | ------------- | ------------- | -------------|
| updateNotificationRuleRequest | [**APIupdateNotificationRuleRequest**](NotificationRuleAdminService.md#APIupdateNotificationRuleRequest)|-|-|

### Return type

**Object**


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |

## updateNotificationRuleWithHttpInfo

> ApiResponse<Object> updateNotificationRuleWithHttpInfo(updateNotificationRuleRequest)



更新通知规则启用状态。

### Example

```java
// Import classes:
import com.bass.bbs.ApiClient;
import com.bass.bbs.ApiException;
import com.bass.bbs.ApiResponse;
import com.bass.bbs.Configuration;
import com.bass.bbs.models.*;
import com.bass.bbs.api.NotificationRuleAdminService;
import com.bass.bbs.api.NotificationRuleAdminService.*;

public class Example {
    public static void main(String[] args) {
        ApiClient defaultClient = Configuration.getDefaultApiClient();
        defaultClient.setBasePath("http://localhost");

        NotificationRuleAdminService apiInstance = new NotificationRuleAdminService(defaultClient);
        UpdateNotificationRuleReq updateNotificationRuleReq = new UpdateNotificationRuleReq(); // UpdateNotificationRuleReq | 
        try {
            APIupdateNotificationRuleRequest request = APIupdateNotificationRuleRequest.newBuilder()
                .updateNotificationRuleReq(updateNotificationRuleReq)
                .build();
            ApiResponse<Object> response = apiInstance.updateNotificationRuleWithHttpInfo(request);
            System.out.println("Status code: " + response.getStatusCode());
            System.out.println("Response headers: " + response.getHeaders());
            System.out.println("Response body: " + response.getData());
        } catch (ApiException e) {
            System.err.println("Exception when calling NotificationRuleAdminService#updateNotificationRule");
            System.err.println("Status code: " + e.getCode());
            System.err.println("Response headers: " + e.getResponseHeaders());
            System.err.println("Reason: " + e.getResponseBody());
            e.printStackTrace();
        }
    }
}
```

### Parameters

|    Name      |    Type       | Description   |     Notes    |
|------------- | ------------- | ------------- | -------------|
| updateNotificationRuleRequest | [**APIupdateNotificationRuleRequest**](NotificationRuleAdminService.md#APIupdateNotificationRuleRequest)|-|-|

### Return type

ApiResponse<**Object**>


### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |


<a id="APIupdateNotificationRuleRequest"></a>
## APIupdateNotificationRuleRequest
### Properties

|     Name      |    Type       | Description   |     Notes    |
| ------------- | ------------- | ------------- | -------------|
| **updateNotificationRuleReq** | [**UpdateNotificationRuleReq**](UpdateNotificationRuleReq.md) |  | |


