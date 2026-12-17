# DelayedTaskExecutionRecord

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | Option<**String**> | 执行记录 ID。 | [optional]
**delayed_task_id** | Option<**String**> | 延迟任务 ID。 | [optional]
**delayed_task_version** | Option<**String**> | 延迟任务配置版本。 | [optional]
**idempotency_key** | Option<**String**> | 本次延迟执行幂等键。 | [optional]
**trigger_type** | Option<**TriggerType**> | 触发类型。 (enum: SCHEDULER_TASK_TRIGGER_TYPE_UNSPECIFIED, SCHEDULER_TASK_TRIGGER_TYPE_SCHEDULE, SCHEDULER_TASK_TRIGGER_TYPE_MANUAL) | [optional]
**schedule_key** | Option<**String**> | 调度消息唯一键。 | [optional]
**scheduled_at** | Option<**chrono::DateTime<chrono::FixedOffset>**> | 计划执行时间。 | [optional]
**started_at** | Option<**chrono::DateTime<chrono::FixedOffset>**> | 开始时间。 | [optional]
**finished_at** | Option<**chrono::DateTime<chrono::FixedOffset>**> | 结束时间。 | [optional]
**duration_ms** | Option<**String**> | 执行耗时毫秒。 | [optional]
**status** | Option<**Status**> | 执行状态。 (enum: SCHEDULER_TASK_EXECUTION_STATUS_UNSPECIFIED, SCHEDULER_TASK_EXECUTION_STATUS_PENDING, SCHEDULER_TASK_EXECUTION_STATUS_RUNNING, SCHEDULER_TASK_EXECUTION_STATUS_SUCCESS, SCHEDULER_TASK_EXECUTION_STATUS_FAILED, SCHEDULER_TASK_EXECUTION_STATUS_TIMEOUT, SCHEDULER_TASK_EXECUTION_STATUS_CANCELED, SCHEDULER_TASK_EXECUTION_STATUS_SKIPPED, SCHEDULER_TASK_EXECUTION_STATUS_RETRY_PENDING) | [optional]
**attempt** | Option<**i32**> | 当前尝试次数。 | [optional]
**max_attempts** | Option<**i32**> | 最大尝试次数。 | [optional]
**timeout_seconds** | Option<**i32**> | 执行超时秒数。 | [optional]
**worker_id** | Option<**String**> | 执行节点标识。 | [optional]
**payload** | Option<**String**> | 执行参数快照。 | [optional]
**last_error** | Option<**String**> | 最近错误摘要。 | [optional]
**trace_id** | Option<**String**> | 链路追踪标识。 | [optional]
**business_key** | Option<**String**> | 业务对象关联键。 | [optional]
**misfire_policy** | Option<**MisfirePolicy**> | 错过计划时间后的处理策略。 (enum: SCHEDULER_TASK_MISFIRE_POLICY_UNSPECIFIED, SCHEDULER_TASK_MISFIRE_POLICY_SKIP, SCHEDULER_TASK_MISFIRE_POLICY_EXECUTE_LATEST, SCHEDULER_TASK_MISFIRE_POLICY_EXECUTE_ALL) | [optional]
**stale_after_seconds** | Option<**i32**> | 过期判断秒数；空值表示不过期。 | [optional]
**operator_id** | Option<**String**> | 创建或注册操作人 ID；自动调度为 0。 | [optional]
**canceled_by_id** | Option<**String**> | 取消操作人 ID；未取消为 0。 | [optional]
**created_at** | Option<**chrono::DateTime<chrono::FixedOffset>**> | 创建时间。 | [optional]
**updated_at** | Option<**chrono::DateTime<chrono::FixedOffset>**> | 更新时间。 | [optional]
**task_title** | Option<**String**> | 关联延迟任务的名称。 | [optional]
**operator_name** | Option<**String**> | 发起人的用户名。 | [optional]
**canceled_by_name** | Option<**String**> | 取消人的用户名。 | [optional]
**task_handler_name** | Option<**TaskHandlerName**> | 关联任务的处理器，用于按原处理器重新触发。 (enum: SCHEDULER_TASK_HANDLER_NAME_UNSPECIFIED, SCHEDULER_TASK_HANDLER_NAME_NOOP, SCHEDULER_TASK_HANDLER_NAME_USER_OUTBOX_PUBLISH_BATCH, SCHEDULER_TASK_HANDLER_NAME_USER_UNBAN_ACCOUNTS, SCHEDULER_TASK_HANDLER_NAME_USER_SETTLE_LIVENESS, SCHEDULER_TASK_HANDLER_NAME_CONTENT_OUTBOX_PUBLISH_BATCH, SCHEDULER_TASK_HANDLER_NAME_CONTENT_PUBLISH_SCHEDULED_ARTICLES, SCHEDULER_TASK_HANDLER_NAME_CONTENT_FLUSH_ARTICLE_VIEWS, SCHEDULER_TASK_HANDLER_NAME_CONTENT_DRAW_ARTICLE_LOTTERIES, SCHEDULER_TASK_HANDLER_NAME_CONTENT_FINISH_ARTICLE_POLLS, SCHEDULER_TASK_HANDLER_NAME_CONTENT_EXPIRE_ARTICLE_PINS, SCHEDULER_TASK_HANDLER_NAME_PLATFORM_REFRESH_HOLIDAY, SCHEDULER_TASK_HANDLER_NAME_PLATFORM_REFRESH_IP_DATA, SCHEDULER_TASK_HANDLER_NAME_NOTIFY_DELIVER_STATION_ANNOUNCEMENT, SCHEDULER_TASK_HANDLER_NAME_NOTIFY_DELIVER_EMAIL_ANNOUNCEMENT, SCHEDULER_TASK_HANDLER_NAME_NOTIFY_OUTBOX_PUBLISH_BATCH, SCHEDULER_TASK_HANDLER_NAME_SCHEDULER_REFRESH_DELAYED_TASK_SCHEDULES) | [optional]

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


