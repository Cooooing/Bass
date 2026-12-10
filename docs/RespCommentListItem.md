# RespCommentListItem

查询评论Threads 操作使用的 评论查询物品 数据。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **string** | 评论 ID | [optional] [default to undefined]
**article_id** | **string** | 文章 ID | [optional] [default to undefined]
**content** | **string** | 原始内容 | [optional] [default to undefined]
**content_render** | **string** | 渲染后的内容 | [optional] [default to undefined]
**level** | **number** | 评论层级 | [optional] [default to undefined]
**parent_id** | **string** | 父评论 ID | [optional] [default to undefined]
**reply_id** | **string** | 回复的评论 ID | [optional] [default to undefined]
**reply_count** | **number** | 回复数量 | [optional] [default to undefined]
**like_count** | **number** | 点赞数量 | [optional] [default to undefined]
**thank_count** | **number** | 感谢数量 | [optional] [default to undefined]
**user** | [**RespAccountProfile**](RespAccountProfile.md) | 评论账号展示资料 | [optional] [default to undefined]
**reply_user** | [**RespAccountProfile**](RespAccountProfile.md) | 被回复账号展示资料 | [optional] [default to undefined]
**article** | [**RespArticleBrief**](RespArticleBrief.md) | 所属文章摘要 | [optional] [default to undefined]
**viewer_action_state** | [**RespCommentViewerActionState**](RespCommentViewerActionState.md) | 当前查看账号的评论行为状态 | [optional] [default to undefined]
**restriction** | **string** | 管理限制 | [optional] [default to undefined]
**deleted_at** | **string** | 逻辑删除时间 | [optional] [default to undefined]
**created_by** | **string** | 创建账号 ID | [optional] [default to undefined]
**updated_by** | **string** | 更新账号 ID | [optional] [default to undefined]
**created_at** | **string** | 创建时间 | [optional] [default to undefined]
**updated_at** | **string** | 更新时间 | [optional] [default to undefined]

## Example

```typescript
import { RespCommentListItem } from '@bass/bff_bbs-sdk-axios';

const instance: RespCommentListItem = {
    id,
    article_id,
    content,
    content_render,
    level,
    parent_id,
    reply_id,
    reply_count,
    like_count,
    thank_count,
    user,
    reply_user,
    article,
    viewer_action_state,
    restriction,
    deleted_at,
    created_by,
    updated_by,
    created_at,
    updated_at,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
