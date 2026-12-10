# WebSocketService

All URIs are relative to *http://localhost*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**createWebSocketTicket**](WebSocketService.md#createwebsocketticket) | **POST** /v1/game-idle/ws/create-ticket |  |



## createWebSocketTicket

> CreateWebSocketTicketResp createWebSocketTicket(createWebSocketTicketReq)



创建角色 WS 连接凭证。

### Example

```ts
import {
  Configuration,
  WebSocketService,
} from '@bass/bff_game_idle-sdk-fetch';
import type { CreateWebSocketTicketRequest } from '@bass/bff_game_idle-sdk-fetch';

async function example() {
  console.log("🚀 Testing @bass/bff_game_idle-sdk-fetch SDK...");
  const api = new WebSocketService();

  const body = {
    // CreateWebSocketTicketReq
    createWebSocketTicketReq: ...,
  } satisfies CreateWebSocketTicketRequest;

  try {
    const data = await api.createWebSocketTicket(body);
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
| **createWebSocketTicketReq** | [CreateWebSocketTicketReq](CreateWebSocketTicketReq.md) |  | |

### Return type

[**CreateWebSocketTicketResp**](CreateWebSocketTicketResp.md)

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

