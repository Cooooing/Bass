# \SchedulerScheduledTaskAdminService

All URIs are relative to *http://localhost*

Method | HTTP request | Description
------------- | ------------- | -------------
[**cancel_scheduled_task_execution**](SchedulerScheduledTaskAdminService.md#cancel_scheduled_task_execution) | **POST** /v1/admin/scheduler/scheduled-task-records/cancel | 
[**get_scheduled_task**](SchedulerScheduledTaskAdminService.md#get_scheduled_task) | **POST** /v1/admin/scheduler/scheduled-tasks/get | 
[**list_available_scheduled_tasks**](SchedulerScheduledTaskAdminService.md#list_available_scheduled_tasks) | **POST** /v1/admin/scheduler/scheduled-tasks/available | 
[**list_scheduled_task_versions**](SchedulerScheduledTaskAdminService.md#list_scheduled_task_versions) | **POST** /v1/admin/scheduler/scheduled-tasks/versions | 
[**page_scheduled_task_execution_records**](SchedulerScheduledTaskAdminService.md#page_scheduled_task_execution_records) | **POST** /v1/admin/scheduler/scheduled-task-records/page | 
[**page_scheduled_tasks**](SchedulerScheduledTaskAdminService.md#page_scheduled_tasks) | **POST** /v1/admin/scheduler/scheduled-tasks/page | 
[**trigger_scheduled_task**](SchedulerScheduledTaskAdminService.md#trigger_scheduled_task) | **POST** /v1/admin/scheduler/scheduled-tasks/trigger | 
[**upsert_scheduled_task**](SchedulerScheduledTaskAdminService.md#upsert_scheduled_task) | **POST** /v1/admin/scheduler/scheduled-tasks | 



## cancel_scheduled_task_execution

> models::CancelScheduledTaskExecutionResp cancel_scheduled_task_execution(cancel_scheduled_task_execution_req)


取消尚可取消的定时任务执行记录。

### Parameters


Name | Type | Description  | Required | Notes
------------- | ------------- | ------------- | ------------- | -------------
**cancel_scheduled_task_execution_req** | [**CancelScheduledTaskExecutionReq**](CancelScheduledTaskExecutionReq.md) |  | [required] |

### Return type

[**models::CancelScheduledTaskExecutionResp**](CancelScheduledTaskExecution_Resp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)


## get_scheduled_task

> models::GetScheduledTaskResp get_scheduled_task(get_scheduled_task_req)


查询指定定时任务配置。

### Parameters


Name | Type | Description  | Required | Notes
------------- | ------------- | ------------- | ------------- | -------------
**get_scheduled_task_req** | [**GetScheduledTaskReq**](GetScheduledTaskReq.md) |  | [required] |

### Return type

[**models::GetScheduledTaskResp**](GetScheduledTask_Resp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)


## list_available_scheduled_tasks

> models::ListAvailableScheduledTasksResp list_available_scheduled_tasks(list_available_scheduled_tasks_req)


查询代码中已注册的定时任务处理器。

### Parameters


Name | Type | Description  | Required | Notes
------------- | ------------- | ------------- | ------------- | -------------
**list_available_scheduled_tasks_req** | [**ListAvailableScheduledTasksReq**](ListAvailableScheduledTasksReq.md) |  | [required] |

### Return type

[**models::ListAvailableScheduledTasksResp**](ListAvailableScheduledTasks_Resp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)


## list_scheduled_task_versions

> models::ListScheduledTaskVersionsResp list_scheduled_task_versions(list_scheduled_task_versions_req)


分页查询定时任务历史版本。

### Parameters


Name | Type | Description  | Required | Notes
------------- | ------------- | ------------- | ------------- | -------------
**list_scheduled_task_versions_req** | [**ListScheduledTaskVersionsReq**](ListScheduledTaskVersionsReq.md) |  | [required] |

### Return type

[**models::ListScheduledTaskVersionsResp**](ListScheduledTaskVersions_Resp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)


## page_scheduled_task_execution_records

> models::PageScheduledTaskExecutionRecordsResp page_scheduled_task_execution_records(page_scheduled_task_execution_records_req)


分页查询定时任务执行记录。

### Parameters


Name | Type | Description  | Required | Notes
------------- | ------------- | ------------- | ------------- | -------------
**page_scheduled_task_execution_records_req** | [**PageScheduledTaskExecutionRecordsReq**](PageScheduledTaskExecutionRecordsReq.md) |  | [required] |

### Return type

[**models::PageScheduledTaskExecutionRecordsResp**](PageScheduledTaskExecutionRecords_Resp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)


## page_scheduled_tasks

> models::PageScheduledTasksResp page_scheduled_tasks(page_scheduled_tasks_req)


分页查询定时任务配置。

### Parameters


Name | Type | Description  | Required | Notes
------------- | ------------- | ------------- | ------------- | -------------
**page_scheduled_tasks_req** | [**PageScheduledTasksReq**](PageScheduledTasksReq.md) |  | [required] |

### Return type

[**models::PageScheduledTasksResp**](PageScheduledTasks_Resp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)


## trigger_scheduled_task

> models::TriggerScheduledTaskResp trigger_scheduled_task(trigger_scheduled_task_req)


按指定参数手动触发一次定时任务。

### Parameters


Name | Type | Description  | Required | Notes
------------- | ------------- | ------------- | ------------- | -------------
**trigger_scheduled_task_req** | [**TriggerScheduledTaskReq**](TriggerScheduledTaskReq.md) |  | [required] |

### Return type

[**models::TriggerScheduledTaskResp**](TriggerScheduledTask_Resp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)


## upsert_scheduled_task

> models::UpsertScheduledTaskResp upsert_scheduled_task(upsert_scheduled_task_req)


创建或更新定时任务配置。

### Parameters


Name | Type | Description  | Required | Notes
------------- | ------------- | ------------- | ------------- | -------------
**upsert_scheduled_task_req** | [**UpsertScheduledTaskReq**](UpsertScheduledTaskReq.md) |  | [required] |

### Return type

[**models::UpsertScheduledTaskResp**](UpsertScheduledTask_Resp.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

