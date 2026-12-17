# ScheduledTaskVersion

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | Option<**String**> | 历史快照 ID。 | [optional]
**scheduled_task_id** | Option<**String**> | 定时任务 ID。 | [optional]
**version** | Option<**String**> | 配置版本号。 | [optional]
**handler_name** | Option<**HandlerName**> | 代码内任务处理器快照。 (enum: SCHEDULER_TASK_HANDLER_NAME_UNSPECIFIED, SCHEDULER_TASK_HANDLER_NAME_NOOP, SCHEDULER_TASK_HANDLER_NAME_USER_OUTBOX_PUBLISH_BATCH, SCHEDULER_TASK_HANDLER_NAME_USER_UNBAN_ACCOUNTS, SCHEDULER_TASK_HANDLER_NAME_USER_SETTLE_LIVENESS, SCHEDULER_TASK_HANDLER_NAME_CONTENT_OUTBOX_PUBLISH_BATCH, SCHEDULER_TASK_HANDLER_NAME_CONTENT_PUBLISH_SCHEDULED_ARTICLES, SCHEDULER_TASK_HANDLER_NAME_CONTENT_FLUSH_ARTICLE_VIEWS, SCHEDULER_TASK_HANDLER_NAME_CONTENT_DRAW_ARTICLE_LOTTERIES, SCHEDULER_TASK_HANDLER_NAME_CONTENT_FINISH_ARTICLE_POLLS, SCHEDULER_TASK_HANDLER_NAME_CONTENT_EXPIRE_ARTICLE_PINS, SCHEDULER_TASK_HANDLER_NAME_PLATFORM_REFRESH_HOLIDAY, SCHEDULER_TASK_HANDLER_NAME_PLATFORM_REFRESH_IP_DATA, SCHEDULER_TASK_HANDLER_NAME_NOTIFY_DELIVER_STATION_ANNOUNCEMENT, SCHEDULER_TASK_HANDLER_NAME_NOTIFY_DELIVER_EMAIL_ANNOUNCEMENT, SCHEDULER_TASK_HANDLER_NAME_NOTIFY_OUTBOX_PUBLISH_BATCH, SCHEDULER_TASK_HANDLER_NAME_SCHEDULER_REFRESH_DELAYED_TASK_SCHEDULES) | [optional]
**title** | Option<**String**> | 展示标题快照。 | [optional]
**description** | Option<**String**> | 任务说明快照。 | [optional]
**enabled** | Option<**bool**> | 是否启用快照。 | [optional]
**cron_spec** | Option<**String**> | Cron 表达式快照。 | [optional]
**payload** | Option<**String**> | 默认 JSON 参数快照。 | [optional]
**timeout_seconds** | Option<**i32**> | 超时秒数快照。 | [optional]
**stale_after_seconds** | Option<**i32**> | 过期窗口秒数快照；为空表示不过期。 | [optional]
**max_attempts** | Option<**i32**> | 最大尝试次数快照。 | [optional]
**misfire_policy** | Option<**MisfirePolicy**> | 错过计划时间的处理策略快照。 (enum: SCHEDULER_TASK_MISFIRE_POLICY_UNSPECIFIED, SCHEDULER_TASK_MISFIRE_POLICY_SKIP, SCHEDULER_TASK_MISFIRE_POLICY_EXECUTE_LATEST, SCHEDULER_TASK_MISFIRE_POLICY_EXECUTE_ALL) | [optional]
**allow_overlap** | Option<**bool**> | 是否允许重叠执行快照。 | [optional]
**created_at** | Option<**chrono::DateTime<chrono::FixedOffset>**> | 快照创建时间。 | [optional]
**updated_at** | Option<**chrono::DateTime<chrono::FixedOffset>**> | 快照更新时间。 | [optional]

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


