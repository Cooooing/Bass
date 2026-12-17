

# DelayedTaskExecutionRecord

Delayed任务Execution记录 的数据结构。

## Properties

| Name | Type | Description | Notes |
|------------ | ------------- | ------------- | -------------|
|**id** | **String** | 执行记录 ID。 |  [optional] |
|**delayedTaskId** | **String** | 延迟任务 ID。 |  [optional] |
|**delayedTaskVersion** | **String** | 延迟任务配置版本。 |  [optional] |
|**idempotencyKey** | **String** | 本次延迟执行幂等键。 |  [optional] |
|**triggerType** | [**TriggerTypeEnum**](#TriggerTypeEnum) | 触发类型。 |  [optional] |
|**scheduleKey** | **String** | 调度消息唯一键。 |  [optional] |
|**scheduledAt** | **OffsetDateTime** | 计划执行时间。 |  [optional] |
|**startedAt** | **OffsetDateTime** | 开始时间。 |  [optional] |
|**finishedAt** | **OffsetDateTime** | 结束时间。 |  [optional] |
|**durationMs** | **String** | 执行耗时毫秒。 |  [optional] |
|**status** | [**StatusEnum**](#StatusEnum) | 执行状态。 |  [optional] |
|**attempt** | **Integer** | 当前尝试次数。 |  [optional] |
|**maxAttempts** | **Integer** | 最大尝试次数。 |  [optional] |
|**timeoutSeconds** | **Integer** | 执行超时秒数。 |  [optional] |
|**workerId** | **String** | 执行节点标识。 |  [optional] |
|**payload** | **String** | 执行参数快照。 |  [optional] |
|**lastError** | **String** | 最近错误摘要。 |  [optional] |
|**traceId** | **String** | 链路追踪标识。 |  [optional] |
|**businessKey** | **String** | 业务对象关联键。 |  [optional] |
|**misfirePolicy** | [**MisfirePolicyEnum**](#MisfirePolicyEnum) | 错过计划时间后的处理策略。 |  [optional] |
|**staleAfterSeconds** | **Integer** | 过期判断秒数；空值表示不过期。 |  [optional] |
|**operatorId** | **String** | 创建或注册操作人 ID；自动调度为 0。 |  [optional] |
|**canceledById** | **String** | 取消操作人 ID；未取消为 0。 |  [optional] |
|**createdAt** | **OffsetDateTime** | 创建时间。 |  [optional] |
|**updatedAt** | **OffsetDateTime** | 更新时间。 |  [optional] |
|**taskTitle** | **String** | 关联延迟任务的名称。 |  [optional] |
|**operatorName** | **String** | 发起人的用户名。 |  [optional] |
|**canceledByName** | **String** | 取消人的用户名。 |  [optional] |
|**taskHandlerName** | [**TaskHandlerNameEnum**](#TaskHandlerNameEnum) | 关联任务的处理器，用于按原处理器重新触发。 |  [optional] |



## Enum: TriggerTypeEnum

| Name | Value |
|---- | -----|
| SCHEDULER_TASK_TRIGGER_TYPE_UNSPECIFIED | &quot;SCHEDULER_TASK_TRIGGER_TYPE_UNSPECIFIED&quot; |
| SCHEDULER_TASK_TRIGGER_TYPE_SCHEDULE | &quot;SCHEDULER_TASK_TRIGGER_TYPE_SCHEDULE&quot; |
| SCHEDULER_TASK_TRIGGER_TYPE_MANUAL | &quot;SCHEDULER_TASK_TRIGGER_TYPE_MANUAL&quot; |



## Enum: StatusEnum

| Name | Value |
|---- | -----|
| SCHEDULER_TASK_EXECUTION_STATUS_UNSPECIFIED | &quot;SCHEDULER_TASK_EXECUTION_STATUS_UNSPECIFIED&quot; |
| SCHEDULER_TASK_EXECUTION_STATUS_PENDING | &quot;SCHEDULER_TASK_EXECUTION_STATUS_PENDING&quot; |
| SCHEDULER_TASK_EXECUTION_STATUS_RUNNING | &quot;SCHEDULER_TASK_EXECUTION_STATUS_RUNNING&quot; |
| SCHEDULER_TASK_EXECUTION_STATUS_SUCCESS | &quot;SCHEDULER_TASK_EXECUTION_STATUS_SUCCESS&quot; |
| SCHEDULER_TASK_EXECUTION_STATUS_FAILED | &quot;SCHEDULER_TASK_EXECUTION_STATUS_FAILED&quot; |
| SCHEDULER_TASK_EXECUTION_STATUS_TIMEOUT | &quot;SCHEDULER_TASK_EXECUTION_STATUS_TIMEOUT&quot; |
| SCHEDULER_TASK_EXECUTION_STATUS_CANCELED | &quot;SCHEDULER_TASK_EXECUTION_STATUS_CANCELED&quot; |
| SCHEDULER_TASK_EXECUTION_STATUS_SKIPPED | &quot;SCHEDULER_TASK_EXECUTION_STATUS_SKIPPED&quot; |
| SCHEDULER_TASK_EXECUTION_STATUS_RETRY_PENDING | &quot;SCHEDULER_TASK_EXECUTION_STATUS_RETRY_PENDING&quot; |



## Enum: MisfirePolicyEnum

| Name | Value |
|---- | -----|
| SCHEDULER_TASK_MISFIRE_POLICY_UNSPECIFIED | &quot;SCHEDULER_TASK_MISFIRE_POLICY_UNSPECIFIED&quot; |
| SCHEDULER_TASK_MISFIRE_POLICY_SKIP | &quot;SCHEDULER_TASK_MISFIRE_POLICY_SKIP&quot; |
| SCHEDULER_TASK_MISFIRE_POLICY_EXECUTE_LATEST | &quot;SCHEDULER_TASK_MISFIRE_POLICY_EXECUTE_LATEST&quot; |
| SCHEDULER_TASK_MISFIRE_POLICY_EXECUTE_ALL | &quot;SCHEDULER_TASK_MISFIRE_POLICY_EXECUTE_ALL&quot; |



## Enum: TaskHandlerNameEnum

| Name | Value |
|---- | -----|
| SCHEDULER_TASK_HANDLER_NAME_UNSPECIFIED | &quot;SCHEDULER_TASK_HANDLER_NAME_UNSPECIFIED&quot; |
| SCHEDULER_TASK_HANDLER_NAME_NOOP | &quot;SCHEDULER_TASK_HANDLER_NAME_NOOP&quot; |
| SCHEDULER_TASK_HANDLER_NAME_USER_OUTBOX_PUBLISH_BATCH | &quot;SCHEDULER_TASK_HANDLER_NAME_USER_OUTBOX_PUBLISH_BATCH&quot; |
| SCHEDULER_TASK_HANDLER_NAME_USER_UNBAN_ACCOUNTS | &quot;SCHEDULER_TASK_HANDLER_NAME_USER_UNBAN_ACCOUNTS&quot; |
| SCHEDULER_TASK_HANDLER_NAME_USER_SETTLE_LIVENESS | &quot;SCHEDULER_TASK_HANDLER_NAME_USER_SETTLE_LIVENESS&quot; |
| SCHEDULER_TASK_HANDLER_NAME_CONTENT_OUTBOX_PUBLISH_BATCH | &quot;SCHEDULER_TASK_HANDLER_NAME_CONTENT_OUTBOX_PUBLISH_BATCH&quot; |
| SCHEDULER_TASK_HANDLER_NAME_CONTENT_PUBLISH_SCHEDULED_ARTICLES | &quot;SCHEDULER_TASK_HANDLER_NAME_CONTENT_PUBLISH_SCHEDULED_ARTICLES&quot; |
| SCHEDULER_TASK_HANDLER_NAME_CONTENT_FLUSH_ARTICLE_VIEWS | &quot;SCHEDULER_TASK_HANDLER_NAME_CONTENT_FLUSH_ARTICLE_VIEWS&quot; |
| SCHEDULER_TASK_HANDLER_NAME_CONTENT_DRAW_ARTICLE_LOTTERIES | &quot;SCHEDULER_TASK_HANDLER_NAME_CONTENT_DRAW_ARTICLE_LOTTERIES&quot; |
| SCHEDULER_TASK_HANDLER_NAME_CONTENT_FINISH_ARTICLE_POLLS | &quot;SCHEDULER_TASK_HANDLER_NAME_CONTENT_FINISH_ARTICLE_POLLS&quot; |
| SCHEDULER_TASK_HANDLER_NAME_CONTENT_EXPIRE_ARTICLE_PINS | &quot;SCHEDULER_TASK_HANDLER_NAME_CONTENT_EXPIRE_ARTICLE_PINS&quot; |
| SCHEDULER_TASK_HANDLER_NAME_PLATFORM_REFRESH_HOLIDAY | &quot;SCHEDULER_TASK_HANDLER_NAME_PLATFORM_REFRESH_HOLIDAY&quot; |
| SCHEDULER_TASK_HANDLER_NAME_PLATFORM_REFRESH_IP_DATA | &quot;SCHEDULER_TASK_HANDLER_NAME_PLATFORM_REFRESH_IP_DATA&quot; |
| SCHEDULER_TASK_HANDLER_NAME_NOTIFY_DELIVER_STATION_ANNOUNCEMENT | &quot;SCHEDULER_TASK_HANDLER_NAME_NOTIFY_DELIVER_STATION_ANNOUNCEMENT&quot; |
| SCHEDULER_TASK_HANDLER_NAME_NOTIFY_DELIVER_EMAIL_ANNOUNCEMENT | &quot;SCHEDULER_TASK_HANDLER_NAME_NOTIFY_DELIVER_EMAIL_ANNOUNCEMENT&quot; |
| SCHEDULER_TASK_HANDLER_NAME_NOTIFY_OUTBOX_PUBLISH_BATCH | &quot;SCHEDULER_TASK_HANDLER_NAME_NOTIFY_OUTBOX_PUBLISH_BATCH&quot; |
| SCHEDULER_TASK_HANDLER_NAME_SCHEDULER_REFRESH_DELAYED_TASK_SCHEDULES | &quot;SCHEDULER_TASK_HANDLER_NAME_SCHEDULER_REFRESH_DELAYED_TASK_SCHEDULES&quot; |



