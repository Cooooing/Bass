
# GetCurrentHolidayResp

获取当前Holiday 的响应数据。

## Properties

Name | Type
------------ | -------------
`date` | Date
`type` | string
`dayName` | string
`holidayName` | string
`daysToHoliday` | number
`daysRemaining` | number

## Example

```typescript
import type { GetCurrentHolidayResp } from '@bass/bff_bbs-sdk-fetch'

// TODO: Update the object below with actual values
const example = {
  "date": null,
  "type": null,
  "dayName": null,
  "holidayName": null,
  "daysToHoliday": null,
  "daysRemaining": null,
} satisfies GetCurrentHolidayResp

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as GetCurrentHolidayResp
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


