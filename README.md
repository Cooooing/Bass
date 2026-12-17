# @bass/bff_bbs_admin-sdk-fetch@0.1.0

A TypeScript SDK client for the localhost API.

## Usage

First, install the SDK from npm.

```bash
npm install @bass/bff_bbs_admin-sdk-fetch --save
```

Next, try it out.


```ts
import {
  Configuration,
  AdminAuthService,
} from '@bass/bff_bbs_admin-sdk-fetch';
import type { GetCurrentAvatarRequest } from '@bass/bff_bbs_admin-sdk-fetch';

async function example() {
  console.log("🚀 Testing @bass/bff_bbs_admin-sdk-fetch SDK...");
  const api = new AdminAuthService();

  try {
    const data = await api.getCurrentAvatar();
    console.log(data);
  } catch (error) {
    console.error(error);
  }
}

// Run the test
example().catch(console.error);
```


## Documentation

### API Endpoints

All URIs are relative to *http://localhost*

| Class | Method | HTTP request | Description
| ----- | ------ | ------------ | -------------
*AdminAuthService* | [**getCurrentAvatar**](docs/AdminAuthService.md#getcurrentavatar) | **GET** /v1/admin/auth/avatar | 
*AdminAuthService* | [**getPrincipal**](docs/AdminAuthService.md#getprincipal) | **POST** /v1/admin/auth/principal | 
*AdminAuthService* | [**login**](docs/AdminAuthService.md#login) | **POST** /v1/admin/auth/login | 
*AdminAuthService* | [**logout**](docs/AdminAuthService.md#logout) | **POST** /v1/admin/auth/logout | 
*AdminAuthService* | [**refreshToken**](docs/AdminAuthService.md#refreshtoken) | **POST** /v1/admin/auth/refresh-token | 
*AdminRbacAPIService* | [**deleteAPIs**](docs/AdminRbacAPIService.md#deleteapis) | **POST** /v1/user/rbac/apis/delete | 
*AdminRbacAPIService* | [**pageAPIs**](docs/AdminRbacAPIService.md#pageapis) | **POST** /v1/user/rbac/apis/page | 
*AdminRbacAccountService* | [**pageAccountRoles**](docs/AdminRbacAccountService.md#pageaccountroles) | **POST** /v1/user/rbac/accounts/roles/page | 
*AdminRbacAccountService* | [**pageAccounts**](docs/AdminRbacAccountService.md#pageaccounts) | **POST** /v1/user/rbac/accounts/page | 
*AdminRbacAccountService* | [**setAccountRoles**](docs/AdminRbacAccountService.md#setaccountroles) | **POST** /v1/user/rbac/accounts/roles | 
*AdminRbacPermissionService* | [**deletePermission**](docs/AdminRbacPermissionService.md#deletepermission) | **POST** /v1/user/rbac/permissions/delete | 
*AdminRbacPermissionService* | [**pagePermissions**](docs/AdminRbacPermissionService.md#pagepermissions) | **POST** /v1/user/rbac/permissions/page | 
*AdminRbacPermissionService* | [**upsertPermission**](docs/AdminRbacPermissionService.md#upsertpermission) | **POST** /v1/user/rbac/permissions | 
*AdminRbacRoleService* | [**deleteRole**](docs/AdminRbacRoleService.md#deleterole) | **POST** /v1/user/rbac/roles/delete | 
*AdminRbacRoleService* | [**pageRoles**](docs/AdminRbacRoleService.md#pageroles) | **POST** /v1/user/rbac/roles/page | 
*AdminRbacRoleService* | [**setRolePermissions**](docs/AdminRbacRoleService.md#setrolepermissions) | **POST** /v1/user/rbac/roles/permissions | 
*AdminRbacRoleService* | [**upsertRole**](docs/AdminRbacRoleService.md#upsertrole) | **POST** /v1/user/rbac/roles | 
*NotificationEmailAnnouncementAdminService* | [**createEmailAnnouncement**](docs/NotificationEmailAnnouncementAdminService.md#createemailannouncement) | **POST** /v1/admin/notification/email-announcements/create | 
*NotificationEmailAnnouncementAdminService* | [**pageEmailAnnouncements**](docs/NotificationEmailAnnouncementAdminService.md#pageemailannouncements) | **POST** /v1/admin/notification/email-announcements/page | 
*NotificationEmailDeliveryAdminService* | [**pageEmailDeliveries**](docs/NotificationEmailDeliveryAdminService.md#pageemaildeliveries) | **POST** /v1/admin/notification/deliveries/email/page | 
*NotificationEmailTemplateAdminService* | [**pageEmailTemplateVersions**](docs/NotificationEmailTemplateAdminService.md#pageemailtemplateversions) | **POST** /v1/admin/notification/templates/email/versions/page | 
*NotificationEmailTemplateAdminService* | [**pageEmailTemplates**](docs/NotificationEmailTemplateAdminService.md#pageemailtemplates) | **POST** /v1/admin/notification/templates/email/page | 
*NotificationEmailTemplateAdminService* | [**updateEmailTemplate**](docs/NotificationEmailTemplateAdminService.md#updateemailtemplate) | **POST** /v1/admin/notification/templates/email/update | 
*NotificationLarkWebhookDeliveryAdminService* | [**pageLarkWebhookDeliveries**](docs/NotificationLarkWebhookDeliveryAdminService.md#pagelarkwebhookdeliveries) | **POST** /v1/admin/notification/deliveries/lark-webhook/page | 
*NotificationLarkWebhookTemplateAdminService* | [**pageLarkWebhookTemplateVersions**](docs/NotificationLarkWebhookTemplateAdminService.md#pagelarkwebhooktemplateversions) | **POST** /v1/admin/notification/templates/lark-webhook/versions/page | 
*NotificationLarkWebhookTemplateAdminService* | [**pageLarkWebhookTemplates**](docs/NotificationLarkWebhookTemplateAdminService.md#pagelarkwebhooktemplates) | **POST** /v1/admin/notification/templates/lark-webhook/page | 
*NotificationLarkWebhookTemplateAdminService* | [**updateLarkWebhookTemplate**](docs/NotificationLarkWebhookTemplateAdminService.md#updatelarkwebhooktemplate) | **POST** /v1/admin/notification/templates/lark-webhook/update | 
*NotificationRuleAdminService* | [**pageEmailNotificationRules**](docs/NotificationRuleAdminService.md#pageemailnotificationrules) | **POST** /v1/admin/notification/rules/email/page | 
*NotificationRuleAdminService* | [**pageLarkWebhookNotificationRules**](docs/NotificationRuleAdminService.md#pagelarkwebhooknotificationrules) | **POST** /v1/admin/notification/rules/lark-webhook/page | 
*NotificationRuleAdminService* | [**pageStationNotificationRules**](docs/NotificationRuleAdminService.md#pagestationnotificationrules) | **POST** /v1/admin/notification/rules/station/page | 
*NotificationRuleAdminService* | [**pageTencentSMSNotificationRules**](docs/NotificationRuleAdminService.md#pagetencentsmsnotificationrules) | **POST** /v1/admin/notification/rules/tencent-sms/page | 
*NotificationRuleAdminService* | [**updateNotificationRule**](docs/NotificationRuleAdminService.md#updatenotificationrule) | **POST** /v1/admin/notification/rules/update | 
*NotificationStationAnnouncementAdminService* | [**createStationAnnouncement**](docs/NotificationStationAnnouncementAdminService.md#createstationannouncement) | **POST** /v1/admin/notification/announcements/create | 
*NotificationStationAnnouncementAdminService* | [**pageStationAnnouncements**](docs/NotificationStationAnnouncementAdminService.md#pagestationannouncements) | **POST** /v1/admin/notification/announcements/page | 
*NotificationStationDeliveryAdminService* | [**pageStationDeliveries**](docs/NotificationStationDeliveryAdminService.md#pagestationdeliveries) | **POST** /v1/admin/notification/deliveries/station/page | 
*NotificationStationTemplateAdminService* | [**pageStationTemplateVersions**](docs/NotificationStationTemplateAdminService.md#pagestationtemplateversions) | **POST** /v1/admin/notification/templates/station/versions/page | 
*NotificationStationTemplateAdminService* | [**pageStationTemplates**](docs/NotificationStationTemplateAdminService.md#pagestationtemplates) | **POST** /v1/admin/notification/templates/station/page | 
*NotificationStationTemplateAdminService* | [**updateStationTemplate**](docs/NotificationStationTemplateAdminService.md#updatestationtemplate) | **POST** /v1/admin/notification/templates/station/update | 
*NotificationTencentSMSDeliveryAdminService* | [**pageTencentSMSDeliveries**](docs/NotificationTencentSMSDeliveryAdminService.md#pagetencentsmsdeliveries) | **POST** /v1/admin/notification/deliveries/tencent-sms/page | 
*NotificationTencentSMSTemplateAdminService* | [**pageTencentSMSTemplateVersions**](docs/NotificationTencentSMSTemplateAdminService.md#pagetencentsmstemplateversions) | **POST** /v1/admin/notification/templates/tencent-sms/versions/page | 
*NotificationTencentSMSTemplateAdminService* | [**pageTencentSMSTemplates**](docs/NotificationTencentSMSTemplateAdminService.md#pagetencentsmstemplates) | **POST** /v1/admin/notification/templates/tencent-sms/page | 
*NotificationTencentSMSTemplateAdminService* | [**updateTencentSMSTemplate**](docs/NotificationTencentSMSTemplateAdminService.md#updatetencentsmstemplate) | **POST** /v1/admin/notification/templates/tencent-sms/update | 
*SchedulerDelayedTaskAdminService* | [**cancelDelayedTaskExecution**](docs/SchedulerDelayedTaskAdminService.md#canceldelayedtaskexecution) | **POST** /v1/admin/scheduler/delayed-task-records/cancel | 
*SchedulerDelayedTaskAdminService* | [**getDelayedTask**](docs/SchedulerDelayedTaskAdminService.md#getdelayedtask) | **POST** /v1/admin/scheduler/delayed-tasks/get | 
*SchedulerDelayedTaskAdminService* | [**listAvailableDelayedTasks**](docs/SchedulerDelayedTaskAdminService.md#listavailabledelayedtasks) | **POST** /v1/admin/scheduler/delayed-tasks/available | 
*SchedulerDelayedTaskAdminService* | [**listDelayedTaskVersions**](docs/SchedulerDelayedTaskAdminService.md#listdelayedtaskversions) | **POST** /v1/admin/scheduler/delayed-tasks/versions | 
*SchedulerDelayedTaskAdminService* | [**pageDelayedTaskExecutionRecords**](docs/SchedulerDelayedTaskAdminService.md#pagedelayedtaskexecutionrecords) | **POST** /v1/admin/scheduler/delayed-task-records/page | 
*SchedulerDelayedTaskAdminService* | [**pageDelayedTasks**](docs/SchedulerDelayedTaskAdminService.md#pagedelayedtasks) | **POST** /v1/admin/scheduler/delayed-tasks/page | 
*SchedulerDelayedTaskAdminService* | [**scheduleDelayedTask**](docs/SchedulerDelayedTaskAdminService.md#scheduledelayedtask) | **POST** /v1/admin/scheduler/delayed-tasks/schedule | 
*SchedulerDelayedTaskAdminService* | [**triggerDelayedTask**](docs/SchedulerDelayedTaskAdminService.md#triggerdelayedtask) | **POST** /v1/admin/scheduler/delayed-tasks/trigger | 
*SchedulerDelayedTaskAdminService* | [**upsertDelayedTask**](docs/SchedulerDelayedTaskAdminService.md#upsertdelayedtask) | **POST** /v1/admin/scheduler/delayed-tasks | 
*SchedulerScheduledTaskAdminService* | [**cancelScheduledTaskExecution**](docs/SchedulerScheduledTaskAdminService.md#cancelscheduledtaskexecution) | **POST** /v1/admin/scheduler/scheduled-task-records/cancel | 
*SchedulerScheduledTaskAdminService* | [**getScheduledTask**](docs/SchedulerScheduledTaskAdminService.md#getscheduledtask) | **POST** /v1/admin/scheduler/scheduled-tasks/get | 
*SchedulerScheduledTaskAdminService* | [**listAvailableScheduledTasks**](docs/SchedulerScheduledTaskAdminService.md#listavailablescheduledtasks) | **POST** /v1/admin/scheduler/scheduled-tasks/available | 
*SchedulerScheduledTaskAdminService* | [**listScheduledTaskVersions**](docs/SchedulerScheduledTaskAdminService.md#listscheduledtaskversions) | **POST** /v1/admin/scheduler/scheduled-tasks/versions | 
*SchedulerScheduledTaskAdminService* | [**pageScheduledTaskExecutionRecords**](docs/SchedulerScheduledTaskAdminService.md#pagescheduledtaskexecutionrecords) | **POST** /v1/admin/scheduler/scheduled-task-records/page | 
*SchedulerScheduledTaskAdminService* | [**pageScheduledTasks**](docs/SchedulerScheduledTaskAdminService.md#pagescheduledtasks) | **POST** /v1/admin/scheduler/scheduled-tasks/page | 
*SchedulerScheduledTaskAdminService* | [**triggerScheduledTask**](docs/SchedulerScheduledTaskAdminService.md#triggerscheduledtask) | **POST** /v1/admin/scheduler/scheduled-tasks/trigger | 
*SchedulerScheduledTaskAdminService* | [**upsertScheduledTask**](docs/SchedulerScheduledTaskAdminService.md#upsertscheduledtask) | **POST** /v1/admin/scheduler/scheduled-tasks | 
*SystemConfigurationService* | [**getBusinessConfiguration**](docs/SystemConfigurationService.md#getbusinessconfiguration) | **POST** /v1/admin/system/configuration | 


### Models

- [AccountReference](docs/AccountReference.md)
- [AccountRole](docs/AccountRole.md)
- [AccountRoleAssignment](docs/AccountRoleAssignment.md)
- [Api](docs/Api.md)
- [AuthorizationBusinessConfiguration](docs/AuthorizationBusinessConfiguration.md)
- [CancelDelayedTaskExecutionReq](docs/CancelDelayedTaskExecutionReq.md)
- [CancelDelayedTaskExecutionResp](docs/CancelDelayedTaskExecutionResp.md)
- [CancelScheduledTaskExecutionReq](docs/CancelScheduledTaskExecutionReq.md)
- [CancelScheduledTaskExecutionResp](docs/CancelScheduledTaskExecutionResp.md)
- [CreateEmailAnnouncementReq](docs/CreateEmailAnnouncementReq.md)
- [CreateEmailAnnouncementResp](docs/CreateEmailAnnouncementResp.md)
- [CreateStationAnnouncementReq](docs/CreateStationAnnouncementReq.md)
- [CreateStationAnnouncementResp](docs/CreateStationAnnouncementResp.md)
- [DelayedTask](docs/DelayedTask.md)
- [DelayedTaskExecutionRecord](docs/DelayedTaskExecutionRecord.md)
- [DelayedTaskVersion](docs/DelayedTaskVersion.md)
- [DeleteAPIsReq](docs/DeleteAPIsReq.md)
- [DeletePermissionReq](docs/DeletePermissionReq.md)
- [DeleteRoleReq](docs/DeleteRoleReq.md)
- [GetBusinessConfigurationResp](docs/GetBusinessConfigurationResp.md)
- [GetCurrentAvatarResp](docs/GetCurrentAvatarResp.md)
- [GetDelayedTaskReq](docs/GetDelayedTaskReq.md)
- [GetDelayedTaskResp](docs/GetDelayedTaskResp.md)
- [GetPrincipalResp](docs/GetPrincipalResp.md)
- [GetScheduledTaskReq](docs/GetScheduledTaskReq.md)
- [GetScheduledTaskResp](docs/GetScheduledTaskResp.md)
- [ImageResp](docs/ImageResp.md)
- [Int64Range](docs/Int64Range.md)
- [ListAvailableDelayedTasksReq](docs/ListAvailableDelayedTasksReq.md)
- [ListAvailableDelayedTasksResp](docs/ListAvailableDelayedTasksResp.md)
- [ListAvailableScheduledTasksReq](docs/ListAvailableScheduledTasksReq.md)
- [ListAvailableScheduledTasksResp](docs/ListAvailableScheduledTasksResp.md)
- [ListDelayedTaskVersionsReq](docs/ListDelayedTaskVersionsReq.md)
- [ListDelayedTaskVersionsResp](docs/ListDelayedTaskVersionsResp.md)
- [ListScheduledTaskVersionsReq](docs/ListScheduledTaskVersionsReq.md)
- [ListScheduledTaskVersionsResp](docs/ListScheduledTaskVersionsResp.md)
- [LoginReq](docs/LoginReq.md)
- [LoginResp](docs/LoginResp.md)
- [NotificationEmailAnnouncementQuery](docs/NotificationEmailAnnouncementQuery.md)
- [NotificationEmailAnnouncementRecipient](docs/NotificationEmailAnnouncementRecipient.md)
- [NotificationEmailAnnouncementRow](docs/NotificationEmailAnnouncementRow.md)
- [NotificationRuleRow](docs/NotificationRuleRow.md)
- [PageAPIsReq](docs/PageAPIsReq.md)
- [PageAPIsResp](docs/PageAPIsResp.md)
- [PageAccountRolesReq](docs/PageAccountRolesReq.md)
- [PageAccountRolesResp](docs/PageAccountRolesResp.md)
- [PageAccountsReq](docs/PageAccountsReq.md)
- [PageAccountsResp](docs/PageAccountsResp.md)
- [PageDelayedTaskExecutionRecordsReq](docs/PageDelayedTaskExecutionRecordsReq.md)
- [PageDelayedTaskExecutionRecordsResp](docs/PageDelayedTaskExecutionRecordsResp.md)
- [PageDelayedTasksReq](docs/PageDelayedTasksReq.md)
- [PageDelayedTasksResp](docs/PageDelayedTasksResp.md)
- [PageEmailAnnouncementsReq](docs/PageEmailAnnouncementsReq.md)
- [PageEmailAnnouncementsResp](docs/PageEmailAnnouncementsResp.md)
- [PageEmailDeliveriesReq](docs/PageEmailDeliveriesReq.md)
- [PageEmailDeliveriesResp](docs/PageEmailDeliveriesResp.md)
- [PageEmailNotificationRulesReq](docs/PageEmailNotificationRulesReq.md)
- [PageEmailNotificationRulesResp](docs/PageEmailNotificationRulesResp.md)
- [PageEmailTemplateVersionsReq](docs/PageEmailTemplateVersionsReq.md)
- [PageEmailTemplateVersionsResp](docs/PageEmailTemplateVersionsResp.md)
- [PageEmailTemplatesReq](docs/PageEmailTemplatesReq.md)
- [PageEmailTemplatesResp](docs/PageEmailTemplatesResp.md)
- [PageLarkWebhookDeliveriesReq](docs/PageLarkWebhookDeliveriesReq.md)
- [PageLarkWebhookDeliveriesResp](docs/PageLarkWebhookDeliveriesResp.md)
- [PageLarkWebhookNotificationRulesReq](docs/PageLarkWebhookNotificationRulesReq.md)
- [PageLarkWebhookNotificationRulesResp](docs/PageLarkWebhookNotificationRulesResp.md)
- [PageLarkWebhookTemplateVersionsReq](docs/PageLarkWebhookTemplateVersionsReq.md)
- [PageLarkWebhookTemplateVersionsResp](docs/PageLarkWebhookTemplateVersionsResp.md)
- [PageLarkWebhookTemplatesReq](docs/PageLarkWebhookTemplatesReq.md)
- [PageLarkWebhookTemplatesResp](docs/PageLarkWebhookTemplatesResp.md)
- [PagePermissionsReq](docs/PagePermissionsReq.md)
- [PagePermissionsResp](docs/PagePermissionsResp.md)
- [PageReq](docs/PageReq.md)
- [PageResp](docs/PageResp.md)
- [PageRolesReq](docs/PageRolesReq.md)
- [PageRolesResp](docs/PageRolesResp.md)
- [PageScheduledTaskExecutionRecordsReq](docs/PageScheduledTaskExecutionRecordsReq.md)
- [PageScheduledTaskExecutionRecordsResp](docs/PageScheduledTaskExecutionRecordsResp.md)
- [PageScheduledTasksReq](docs/PageScheduledTasksReq.md)
- [PageScheduledTasksResp](docs/PageScheduledTasksResp.md)
- [PageStationAnnouncementsReq](docs/PageStationAnnouncementsReq.md)
- [PageStationAnnouncementsResp](docs/PageStationAnnouncementsResp.md)
- [PageStationDeliveriesReq](docs/PageStationDeliveriesReq.md)
- [PageStationDeliveriesResp](docs/PageStationDeliveriesResp.md)
- [PageStationNotificationRulesReq](docs/PageStationNotificationRulesReq.md)
- [PageStationNotificationRulesResp](docs/PageStationNotificationRulesResp.md)
- [PageStationTemplateVersionsReq](docs/PageStationTemplateVersionsReq.md)
- [PageStationTemplateVersionsResp](docs/PageStationTemplateVersionsResp.md)
- [PageStationTemplatesReq](docs/PageStationTemplatesReq.md)
- [PageStationTemplatesResp](docs/PageStationTemplatesResp.md)
- [PageTencentSMSDeliveriesReq](docs/PageTencentSMSDeliveriesReq.md)
- [PageTencentSMSDeliveriesResp](docs/PageTencentSMSDeliveriesResp.md)
- [PageTencentSMSNotificationRulesReq](docs/PageTencentSMSNotificationRulesReq.md)
- [PageTencentSMSNotificationRulesResp](docs/PageTencentSMSNotificationRulesResp.md)
- [PageTencentSMSTemplateVersionsReq](docs/PageTencentSMSTemplateVersionsReq.md)
- [PageTencentSMSTemplateVersionsResp](docs/PageTencentSMSTemplateVersionsResp.md)
- [PageTencentSMSTemplatesReq](docs/PageTencentSMSTemplatesReq.md)
- [PageTencentSMSTemplatesResp](docs/PageTencentSMSTemplatesResp.md)
- [Permission](docs/Permission.md)
- [RbacAccount](docs/RbacAccount.md)
- [RefreshTokenReq](docs/RefreshTokenReq.md)
- [RefreshTokenResp](docs/RefreshTokenResp.md)
- [ReqDelayedTaskExecutionRecordsQuery](docs/ReqDelayedTaskExecutionRecordsQuery.md)
- [ReqDelayedTasksQuery](docs/ReqDelayedTasksQuery.md)
- [ReqPasswordCredential](docs/ReqPasswordCredential.md)
- [ReqQuery](docs/ReqQuery.md)
- [ReqScheduledTaskExecutionRecordsQuery](docs/ReqScheduledTaskExecutionRecordsQuery.md)
- [ReqScheduledTasksQuery](docs/ReqScheduledTasksQuery.md)
- [RespAvailableTask](docs/RespAvailableTask.md)
- [RespEmailDeliveryRow](docs/RespEmailDeliveryRow.md)
- [RespEmailTemplateRow](docs/RespEmailTemplateRow.md)
- [RespEmailTemplateVersionRow](docs/RespEmailTemplateVersionRow.md)
- [RespLarkWebhookDeliveryRow](docs/RespLarkWebhookDeliveryRow.md)
- [RespLarkWebhookTemplateRow](docs/RespLarkWebhookTemplateRow.md)
- [RespLarkWebhookTemplateVersionRow](docs/RespLarkWebhookTemplateVersionRow.md)
- [RespPermission](docs/RespPermission.md)
- [RespRole](docs/RespRole.md)
- [RespStationDeliveryRow](docs/RespStationDeliveryRow.md)
- [RespStationTemplateRow](docs/RespStationTemplateRow.md)
- [RespStationTemplateVersionRow](docs/RespStationTemplateVersionRow.md)
- [RespTencentSMSDeliveryRow](docs/RespTencentSMSDeliveryRow.md)
- [RespTencentSMSTemplateRow](docs/RespTencentSMSTemplateRow.md)
- [RespTencentSMSTemplateVersionRow](docs/RespTencentSMSTemplateVersionRow.md)
- [Role](docs/Role.md)
- [ScheduleDelayedTaskReq](docs/ScheduleDelayedTaskReq.md)
- [ScheduleDelayedTaskResp](docs/ScheduleDelayedTaskResp.md)
- [ScheduledTask](docs/ScheduledTask.md)
- [ScheduledTaskExecutionRecord](docs/ScheduledTaskExecutionRecord.md)
- [ScheduledTaskVersion](docs/ScheduledTaskVersion.md)
- [SetAccountRolesReq](docs/SetAccountRolesReq.md)
- [SetRolePermissionsReq](docs/SetRolePermissionsReq.md)
- [StationAnnouncementQuery](docs/StationAnnouncementQuery.md)
- [StationAnnouncementRecipient](docs/StationAnnouncementRecipient.md)
- [StationAnnouncementRow](docs/StationAnnouncementRow.md)
- [TimeRange](docs/TimeRange.md)
- [TriggerDelayedTaskReq](docs/TriggerDelayedTaskReq.md)
- [TriggerDelayedTaskResp](docs/TriggerDelayedTaskResp.md)
- [TriggerScheduledTaskReq](docs/TriggerScheduledTaskReq.md)
- [TriggerScheduledTaskResp](docs/TriggerScheduledTaskResp.md)
- [UpdateEmailTemplateReq](docs/UpdateEmailTemplateReq.md)
- [UpdateEmailTemplateResp](docs/UpdateEmailTemplateResp.md)
- [UpdateLarkWebhookTemplateReq](docs/UpdateLarkWebhookTemplateReq.md)
- [UpdateLarkWebhookTemplateResp](docs/UpdateLarkWebhookTemplateResp.md)
- [UpdateNotificationRuleReq](docs/UpdateNotificationRuleReq.md)
- [UpdateStationTemplateReq](docs/UpdateStationTemplateReq.md)
- [UpdateStationTemplateResp](docs/UpdateStationTemplateResp.md)
- [UpdateTencentSMSTemplateReq](docs/UpdateTencentSMSTemplateReq.md)
- [UpdateTencentSMSTemplateResp](docs/UpdateTencentSMSTemplateResp.md)
- [UpsertDelayedTaskReq](docs/UpsertDelayedTaskReq.md)
- [UpsertDelayedTaskResp](docs/UpsertDelayedTaskResp.md)
- [UpsertPermissionReq](docs/UpsertPermissionReq.md)
- [UpsertPermissionResp](docs/UpsertPermissionResp.md)
- [UpsertRoleReq](docs/UpsertRoleReq.md)
- [UpsertRoleResp](docs/UpsertRoleResp.md)
- [UpsertScheduledTaskReq](docs/UpsertScheduledTaskReq.md)
- [UpsertScheduledTaskResp](docs/UpsertScheduledTaskResp.md)

### Authorization

Endpoints do not require authorization.


## About

This TypeScript SDK client supports the [Fetch API](https://fetch.spec.whatwg.org/)
and is automatically generated by the
[OpenAPI Generator](https://openapi-generator.tech) project:

- API version: `1.0.0`
- Package version: `0.1.0`
- Generator version: `7.22.0`
- Build package: `org.openapitools.codegen.languages.TypeScriptFetchClientCodegen`

The generated npm module supports the following:

- Environments
  * Node.js
  * Webpack
  * Browserify
- Language levels
  * ES5 - you must have a Promises/A+ library installed
  * ES6
- Module systems
  * CommonJS
  * ES6 module system


## Development

### Building

To build the TypeScript source code, you need to have Node.js and npm installed.
After cloning the repository, navigate to the project directory and run:

```bash
npm install
npm run build
```

### Publishing

Once you've built the package, you can publish it to npm:

```bash
npm publish
```

## License

[]()
