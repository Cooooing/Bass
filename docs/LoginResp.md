

# LoginResp

登录 的响应数据。

## Properties

| Name | Type | Description | Notes |
|------------ | ------------- | ------------- | -------------|
|**accessToken** | **String** | 访问令牌 |  [optional] |
|**refreshToken** | **String** | 刷新令牌 |  [optional] |
|**accessTokenExpiresAt** | **OffsetDateTime** | 访问令牌过期时间 |  [optional] |
|**refreshTokenExpiresAt** | **OffsetDateTime** | 刷新令牌空闲过期时间 |  [optional] |
|**sessionExpiresAt** | **OffsetDateTime** | session 绝对过期时间 |  [optional] |
|**account** | [**RespAccount**](RespAccount.md) | 当前账号完整资料 |  [optional] |



