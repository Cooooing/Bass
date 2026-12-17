# DelayedTaskExecutionRecord

Delayed任务Execution记录 的数据结构。

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **string** | 执行记录 ID。 | [optional] [default to undefined]
**delayed_task_id** | **string** | 延迟任务 ID。 | [optional] [default to undefined]
**delayed_task_version** | **string** | 延迟任务配置版本。 | [optional] [default to undefined]
**idempotency_key** | **string** | 本次延迟执行幂等键。 | [optional] [default to undefined]
**trigger_type** | **string** | 触发类型。 | [optional] [default to undefined]
**schedule_key** | **string** | 调度消息唯一键。 | [optional] [default to undefined]
**scheduled_at** | **string** | 计划执行时间。 | [optional] [default to undefined]
**started_at** | **string** | 开始时间。 | [optional] [default to undefined]
**finished_at** | **string** | 结束时间。 | [optional] [default to undefined]
**duration_ms** | **string** | 执行耗时毫秒。 | [optional] [default to undefined]
**status** | **string** | 执行状态。 | [optional] [default to undefined]
**attempt** | **number** | 当前尝试次数。 | [optional] [default to undefined]
**max_attempts** | **number** | 最大尝试次数。 | [optional] [default to undefined]
**timeout_seconds** | **number** | 执行超时秒数。 | [optional] [default to undefined]
**worker_id** | **string** | 执行节点标识。 | [optional] [default to undefined]
**payload** | **string** | 执行参数快照。 | [optional] [default to undefined]
**last_error** | **string** | 最近错误摘要。 | [optional] [default to undefined]
**trace_id** | **string** | 链路追踪标识。 | [optional] [default to undefined]
**business_key** | **string** | 业务对象关联键。 | [optional] [default to undefined]
**misfire_policy** | **string** | 错过计划时间后的处理策略。 | [optional] [default to undefined]
**stale_after_seconds** | **number** | 过期判断秒数；空值表示不过期。 | [optional] [default to undefined]
**operator_id** | **string** | 创建或注册操作人 ID；自动调度为 0。 | [optional] [default to undefined]
**canceled_by_id** | **string** | 取消操作人 ID；未取消为 0。 | [optional] [default to undefined]
**created_at** | **string** | 创建时间。 | [optional] [default to undefined]
**updated_at** | **string** | 更新时间。 | [optional] [default to undefined]
**task_title** | **string** | 关联延迟任务的名称。 | [optional] [default to undefined]
**operator_name** | **string** | 发起人的用户名。 | [optional] [default to undefined]
**canceled_by_name** | **string** | 取消人的用户名。 | [optional] [default to undefined]
**task_handler_name** | **string** | 关联任务的处理器，用于按原处理器重新触发。 | [optional] [default to undefined]

## Example

```typescript
import { DelayedTaskExecutionRecord } from '@bass/bff_bbs_admin-sdk-axios';

const instance: DelayedTaskExecutionRecord = {
    id,
    delayed_task_id,
    delayed_task_version,
    idempotency_key,
    trigger_type,
    schedule_key,
    scheduled_at,
    started_at,
    finished_at,
    duration_ms,
    status,
    attempt,
    max_attempts,
    timeout_seconds,
    worker_id,
    payload,
    last_error,
    trace_id,
    business_key,
    misfire_policy,
    stale_after_seconds,
    operator_id,
    canceled_by_id,
    created_at,
    updated_at,
    task_title,
    operator_name,
    canceled_by_name,
    task_handler_name,
};
```

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
