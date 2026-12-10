## @bass/bff_bbs_admin-sdk-axios@0.1.0

This generator creates TypeScript/JavaScript client that utilizes [axios](https://github.com/axios/axios). The generated Node module can be used in the following environments:

Environment
* Node.js
* Webpack
* Browserify

Language level
* ES5 - you must have a Promises/A+ library installed
* ES6

Module system
* CommonJS
* ES6 module system

It can be used in both TypeScript and JavaScript. In TypeScript, the definition will be automatically resolved via `package.json`. ([Reference](https://www.typescriptlang.org/docs/handbook/declaration-files/consumption.html))

### Building

To build and compile the typescript sources to javascript use:
```
npm install
npm run build
```

### Publishing

First build the package then run `npm publish`

### Consuming

navigate to the folder of your consuming project and run one of the following commands.

_published:_

```
npm install @bass/bff_bbs_admin-sdk-axios@0.1.0 --save
```

_unPublished (not recommended):_

```
npm install PATH_TO_GENERATED_PACKAGE --save
```

### Documentation for API Endpoints

All URIs are relative to *http://localhost*

Class | Method | HTTP request | Description
------------ | ------------- | ------------- | -------------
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
*SystemConfigurationService* | [**getBusinessConfiguration**](docs/SystemConfigurationService.md#getbusinessconfiguration) | **POST** /v1/admin/system/configuration | 


### Documentation For Models

 - [AccountReference](docs/AccountReference.md)
 - [AccountRole](docs/AccountRole.md)
 - [AccountRoleAssignment](docs/AccountRoleAssignment.md)
 - [Api](docs/Api.md)
 - [AuthorizationBusinessConfiguration](docs/AuthorizationBusinessConfiguration.md)
 - [DeleteAPIsReq](docs/DeleteAPIsReq.md)
 - [DeletePermissionReq](docs/DeletePermissionReq.md)
 - [DeleteRoleReq](docs/DeleteRoleReq.md)
 - [GetBusinessConfigurationResp](docs/GetBusinessConfigurationResp.md)
 - [GetCurrentAvatarResp](docs/GetCurrentAvatarResp.md)
 - [GetPrincipalResp](docs/GetPrincipalResp.md)
 - [ImageResp](docs/ImageResp.md)
 - [LoginReq](docs/LoginReq.md)
 - [LoginResp](docs/LoginResp.md)
 - [PageAPIsReq](docs/PageAPIsReq.md)
 - [PageAPIsResp](docs/PageAPIsResp.md)
 - [PageAccountRolesReq](docs/PageAccountRolesReq.md)
 - [PageAccountRolesResp](docs/PageAccountRolesResp.md)
 - [PageAccountsReq](docs/PageAccountsReq.md)
 - [PageAccountsResp](docs/PageAccountsResp.md)
 - [PagePermissionsReq](docs/PagePermissionsReq.md)
 - [PagePermissionsResp](docs/PagePermissionsResp.md)
 - [PageReq](docs/PageReq.md)
 - [PageResp](docs/PageResp.md)
 - [PageRolesReq](docs/PageRolesReq.md)
 - [PageRolesResp](docs/PageRolesResp.md)
 - [Permission](docs/Permission.md)
 - [RbacAccount](docs/RbacAccount.md)
 - [RefreshTokenReq](docs/RefreshTokenReq.md)
 - [RefreshTokenResp](docs/RefreshTokenResp.md)
 - [ReqPasswordCredential](docs/ReqPasswordCredential.md)
 - [RespPermission](docs/RespPermission.md)
 - [RespRole](docs/RespRole.md)
 - [Role](docs/Role.md)
 - [SetAccountRolesReq](docs/SetAccountRolesReq.md)
 - [SetRolePermissionsReq](docs/SetRolePermissionsReq.md)
 - [UpsertPermissionReq](docs/UpsertPermissionReq.md)
 - [UpsertPermissionResp](docs/UpsertPermissionResp.md)
 - [UpsertRoleReq](docs/UpsertRoleReq.md)
 - [UpsertRoleResp](docs/UpsertRoleResp.md)


<a id="documentation-for-authorization"></a>
## Documentation For Authorization

Endpoints do not require authorization.

