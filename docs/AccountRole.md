

# AccountRole

AccountRole 表示账号当前拥有的角色授权。

## Properties

| Name | Type | Description | Notes |
|------------ | ------------- | ------------- | -------------|
|**role** | [**Role**](Role.md) | 角色。 |  [optional] |
|**grantedBy** | [**AccountReference**](AccountReference.md) | 授权人账号。 |  [optional] |
|**expiresAt** | **OffsetDateTime** | 授权过期时间；未设置表示永久。 |  [optional] |
|**createdAt** | **OffsetDateTime** | 授权时间。 |  [optional] |
|**updatedAt** | **OffsetDateTime** | 最后更新时间。 |  [optional] |



