

# ListCommentThreadsResp

查询评论Threads 的响应数据。

## Properties

| Name | Type | Description | Notes |
|------------ | ------------- | ------------- | -------------|
|**page** | [**PageResp**](PageResp.md) | 分页结果 |  [optional] |
|**rows** | [**List&lt;RespCommentThread&gt;**](RespCommentThread.md) | 评论楼层列表 |  [optional] |
|**acceptedAnswer** | [**RespPinnedComment**](RespPinnedComment.md) | 问答已采纳回答；不可见时不返回 |  [optional] |
|**pinnedComment** | [**RespPinnedComment**](RespPinnedComment.md) | 作者手动置顶评论；不可见时不返回 |  [optional] |



