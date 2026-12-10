

# ArticlePoll

文章投票 的数据结构。

## Properties

| Name | Type | Description | Notes |
|------------ | ------------- | ------------- | -------------|
|**endsAt** | **OffsetDateTime** | 截止时间 |  [optional] |
|**maxChoices** | **Integer** | 每人最多选择数 |  [optional] |
|**options** | [**List&lt;ArticlePollOption&gt;**](ArticlePollOption.md) | 投票选项 |  [optional] |
|**selectedOptionIds** | **List&lt;String&gt;** | 当前账号已选选项 ID |  [optional] |
|**resultVisible** | **Boolean** | 当前账号是否可查看实时结果 |  [optional] |
|**participantCount** | **String** | 已投票账号数 |  [optional] |
|**totalVoteCount** | **String** | 所有选项累计票数 |  [optional] |



