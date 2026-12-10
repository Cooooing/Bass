

# LoginReq

登录请求。

## Properties

| Name | Type | Description | Notes |
|------------ | ------------- | ------------- | -------------|
|**type** | [**TypeEnum**](#TypeEnum) | 登录方式；首期支持账号密码。 |  [optional] |
|**passwordCredential** | [**ReqPasswordCredential**](ReqPasswordCredential.md) | 账号密码凭据。 |  [optional] |



## Enum: TypeEnum

| Name | Value |
|---- | -----|
| LOGIN_TYPE_UNSPECIFIED | &quot;LOGIN_TYPE_UNSPECIFIED&quot; |
| LOGIN_TYPE_PASSWORD | &quot;LOGIN_TYPE_PASSWORD&quot; |
| LOGIN_TYPE_EMAIL | &quot;LOGIN_TYPE_EMAIL&quot; |
| LOGIN_TYPE_PHONE | &quot;LOGIN_TYPE_PHONE&quot; |



