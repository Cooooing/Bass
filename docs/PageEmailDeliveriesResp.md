# PageEmailDeliveriesResp

Resp contains email delivery rows and page metadata.

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**rows** | [**Array&lt;RespEmailDeliveryRow&gt;**](RespEmailDeliveryRow.md) | Page rows. | [optional] [default to undefined]
**page** | [**PageResp**](PageResp.md) | Pagination metadata. | [optional] [default to undefined]

## Example

```typescript
import { PageEmailDeliveriesResp } from '@bass/bff_bbs_admin-sdk-axios';

const instance: PageEmailDeliveriesResp = {
    rows,
    page,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
