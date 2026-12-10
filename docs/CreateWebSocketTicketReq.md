
# CreateWebSocketTicketReq

创建WebSocketTicket 的请求参数。

## Properties

Name | Type
------------ | -------------
`characterId` | string

## Example

```typescript
import type { CreateWebSocketTicketReq } from '@bass/bff_game_idle-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "characterId": null,
} satisfies CreateWebSocketTicketReq

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as CreateWebSocketTicketReq
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


