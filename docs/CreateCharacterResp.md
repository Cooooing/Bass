
# CreateCharacterResp

创建角色 的响应数据。

## Properties

Name | Type
------------ | -------------
`row` | [Character](Character.md)

## Example

```typescript
import type { CreateCharacterResp } from '@bass/bff_game_idle-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "row": null,
} satisfies CreateCharacterResp

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as CreateCharacterResp
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


