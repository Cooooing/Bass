# \SchedulerDelayedTaskAdminService

All URIs are relative to *http://localhost*

Method | HTTP request | Description
------------- | ------------- | -------------
[**cancel_delayed_task_execution**](SchedulerDelayedTaskAdminService.md#cancel_delayed_task_execution) | **POST** /v1/admin/scheduler/delayed-task-records/cancel | 
[**get_delayed_task**](SchedulerDelayedTaskAdminService.md#get_delayed_task) | **POST** /v1/admin/scheduler/delayed-tasks/get | 
[**list_available_delayed_tasks**](SchedulerDelayedTaskAdminService.md#list_available_delayed_tasks) | **POST** /v1/admin/scheduler/delayed-tasks/available | 
[**list_delayed_task_versions**](SchedulerDelayedTaskAdminService.md#list_delayed_task_versions) | **POST** /v1/admin/scheduler/delayed-tasks/versions | 
[**page_delayed_task_execution_records**](SchedulerDelayedTaskAdminService.md#page_delayed_task_execution_records) | **POST** /v1/admin/scheduler/delayed-task-records/page | 
[**page_delayed_tasks**](SchedulerDelayedTaskAdminService.md#page_delayed_tasks) | **POST** /v1/admin/scheduler/delayed-tasks/page | 
[**schedule_delayed_task**](SchedulerDelayedTaskAdminService.md#schedule_delayed_task) | **POST** /v1/admin/scheduler/delayed-tasks/schedule | 
[**trigger_delayed_task**](SchedulerDelayedTaskAdminService.md#trigger_delayed_task) | **POST** /v1/admin/scheduler/delayed-tasks/trigger | 
[**upsert_delayed_task**](SchedulerDelayedTaskAdminService.md#upsert_delayed_task) | **POST** /v1/admin/scheduler/delayed-tasks | 



## cancel_delayed_task_execution

> models::CancelDelayedTaskExecutionResp cancel_delayed_task_execution(cancel_delayed_task_execution_req)


取消尚可取消的延迟任务执行记录。

### Parameters


Name | Type | Description  | Required | Notes
------------- | ------------- | ------------- | ------------- | -------------
**cancel_delayed_task_execution_req** | [**CancelDelayedTaskExecutionReq**](CancelDelayedTaskExecutionReq.md) |  | [required] |

### Return type

[**models::CancelDelayedTaskExecutionResp**](CancelDelayedTaskExecution_Resp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)


## get_delayed_task

> models::GetDelayedTaskResp get_delayed_task(get_delayed_task_req)


查询指定延迟任务配置。

### Parameters


Name | Type | Description  | Required | Notes
------------- | ------------- | ------------- | ------------- | -------------
**get_delayed_task_req** | [**GetDelayedTaskReq**](GetDelayedTaskReq.md) |  | [required] |

### Return type

[**models::GetDelayedTaskResp**](GetDelayedTask_Resp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)


## list_available_delayed_tasks

> models::ListAvailableDelayedTasksResp list_available_delayed_tasks(list_available_delayed_tasks_req)


查询代码中已注册的延迟任务处理器。

### Parameters


Name | Type | Description  | Required | Notes
------------- | ------------- | ------------- | ------------- | -------------
**list_available_delayed_tasks_req** | [**ListAvailableDelayedTasksReq**](ListAvailableDelayedTasksReq.md) |  | [required] |

### Return type

[**models::ListAvailableDelayedTasksResp**](ListAvailableDelayedTasks_Resp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)


## list_delayed_task_versions

> models::ListDelayedTaskVersionsResp list_delayed_task_versions(list_delayed_task_versions_req)


分页查询延迟任务历史版本。

### Parameters


Name | Type | Description  | Required | Notes
------------- | ------------- | ------------- | ------------- | -------------
**list_delayed_task_versions_req** | [**ListDelayedTaskVersionsReq**](ListDelayedTaskVersionsReq.md) |  | [required] |

### Return type

[**models::ListDelayedTaskVersionsResp**](ListDelayedTaskVersions_Resp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)


## page_delayed_task_execution_records

> models::PageDelayedTaskExecutionRecordsResp page_delayed_task_execution_records(page_delayed_task_execution_records_req)


分页查询延迟任务执行记录。

### Parameters


Name | Type | Description  | Required | Notes
------------- | ------------- | ------------- | ------------- | -------------
**page_delayed_task_execution_records_req** | [**PageDelayedTaskExecutionRecordsReq**](PageDelayedTaskExecutionRecordsReq.md) |  | [required] |

### Return type

[**models::PageDelayedTaskExecutionRecordsResp**](PageDelayedTaskExecutionRecords_Resp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)


## page_delayed_tasks

> models::PageDelayedTasksResp page_delayed_tasks(page_delayed_tasks_req)


分页查询延迟任务配置。

### Parameters


Name | Type | Description  | Required | Notes
------------- | ------------- | ------------- | ------------- | -------------
**page_delayed_tasks_req** | [**PageDelayedTasksReq**](PageDelayedTasksReq.md) |  | [required] |

### Return type

[**models::PageDelayedTasksResp**](PageDelayedTasks_Resp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)


## schedule_delayed_task

> models::ScheduleDelayedTaskResp schedule_delayed_task(schedule_delayed_task_req)


注册一次延迟任务执行。

### Parameters


Name | Type | Description  | Required | Notes
------------- | ------------- | ------------- | ------------- | -------------
**schedule_delayed_task_req** | [**ScheduleDelayedTaskReq**](ScheduleDelayedTaskReq.md) |  | [required] |

### Return type

[**models::ScheduleDelayedTaskResp**](ScheduleDelayedTask_Resp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)


## trigger_delayed_task

> models::TriggerDelayedTaskResp trigger_delayed_task(trigger_delayed_task_req)


按指定参数立即触发一次延迟任务。

### Parameters


Name | Type | Description  | Required | Notes
------------- | ------------- | ------------- | ------------- | -------------
**trigger_delayed_task_req** | [**TriggerDelayedTaskReq**](TriggerDelayedTaskReq.md) |  | [required] |

### Return type

[**models::TriggerDelayedTaskResp**](TriggerDelayedTask_Resp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)


## upsert_delayed_task

> models::UpsertDelayedTaskResp upsert_delayed_task(upsert_delayed_task_req)


创建或更新延迟任务配置。

### Parameters


Name | Type | Description  | Required | Notes
------------- | ------------- | ------------- | ------------- | -------------
**upsert_delayed_task_req** | [**UpsertDelayedTaskReq**](UpsertDelayedTaskReq.md) |  | [required] |

### Return type

[**models::UpsertDelayedTaskResp**](UpsertDelayedTask_Resp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

