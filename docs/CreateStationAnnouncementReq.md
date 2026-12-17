# CreateStationAnnouncementReq

创建请求。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**is_global** | **boolean** | 是否发送给所有正常账号。 | [optional] [default to undefined]
**user_ids** | **Array&lt;string&gt;** | 定向收件人用户 ID。 | [optional] [default to undefined]
**title** | **string** | 公告标题。 | [optional] [default to undefined]
**content** | **string** | 公告 Markdown 正文。 | [optional] [default to undefined]
**scheduled_at** | **string** | 计划发送时间；未设置时立即发送。 | [optional] [default to undefined]

## Example

```typescript
import { CreateStationAnnouncementReq } from '@bass/bff_bbs_admin-sdk-axios';

const instance: CreateStationAnnouncementReq = {
    is_global,
    user_ids,
    title,
    content,
    scheduled_at,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
