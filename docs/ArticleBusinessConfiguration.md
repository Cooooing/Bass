
# ArticleBusinessConfiguration

ArticleBusinessConfiguration 是文章的通用业务配置。

## Properties

Name | Type
------------ | -------------
`thankPoints` | string
`rewardSetupPoints` | string
`pinPoints` | string
`pinDuration` | string
`authorPinDefaultRank` | number
`pinTotalLimit` | number
`pinDomainLimit` | number
`pinTagLimit` | number
`authorPinLimit` | number
`pinMaxDuration` | string

## Example

```typescript
import type { ArticleBusinessConfiguration } from '@bass/bff_bbs-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "thankPoints": null,
  "rewardSetupPoints": null,
  "pinPoints": null,
  "pinDuration": null,
  "authorPinDefaultRank": null,
  "pinTotalLimit": null,
  "pinDomainLimit": null,
  "pinTagLimit": null,
  "authorPinLimit": null,
  "pinMaxDuration": null,
} satisfies ArticleBusinessConfiguration

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as ArticleBusinessConfiguration
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


