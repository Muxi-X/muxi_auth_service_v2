## 木犀通行证 v2

![travis-ci](https://travis-ci.org/Muxi-X/muxi_auth_service_v2.svg?branch=master)

### 简介

木犀通行证旨在构建统一的木犀内外门户，本仓库为原Python版本基础之上修改而来，使用Go语言重构。

主要依赖：gin + gorm + viper + lexkong/log

支持Go语言版本： Golang 1.12 及以上

### 构建和运行 Build and run

```
make && ./main
```

### 测试 Testing

```
make test
```

### Nacos 配置（SDK v2）

启动时仍使用 `NACOS_AUTH_PASS`，例如
`127.0.0.1:8848?namespace=muxi-auth&username=<user>&password=<url-encoded-password>&group=QA&dataId=auth-config`。
DSN 未指定端口时默认为 8848，未指定 namespace 时仍使用 `public`，group 和 dataId 都必填。

Nacos Go SDK v2.3.6 已在隔离的 Nacos 2.5.2 和 3.2.0 完成配置读取验证，部署前需确保**应用容器**能够访问原 HTTP 端口及其加 1000 的客户端 gRPC 端口（默认 8848/9848）。仅切换 Nacos Web 控制台页面无法替代这一网络连通性要求。

保留现有本地配置降级和 SDK 快照回退策略。缺少 group/dataId、读取失败或配置正文为空时，使用已有的本地配置降级流程；不会把空正文当成有效的远程服务配置。远程配置只在启动时读取一次，读取后关闭 SDK 客户端。

#### 隔离 Nacos 集成测试

在一个开启认证的本地 Nacos 实例上预先创建专用测试 namespace，设置以下变量（禁止使用生产服务器）。用例会创建唯一 group 下的测试文档，检查正确与错误凭据、真实适配器读取及缺配置行为，然后删除该文档：

```shell
NACOS_INTEGRATION_ADDR=127.0.0.1:8848 \
NACOS_INTEGRATION_NAMESPACE='test-namespace' \
NACOS_INTEGRATION_USERNAME='test-user' \
NACOS_INTEGRATION_PASSWORD='test-password' \
go test ./pkg/nacosx -run TestNacosConfigIntegration -count=1
```

### 包管理

go module

```shell
go mod tidy
```

### APIs

详见 [文档](./api.yaml)

### OAuth

采用 OAuth2.0 标准，使用**授权码模式**进行认证。

#### 登录

授权码模式，客户端要求是前后端分离的应用。

流程：

```
Frontend              Backend                 Auth server

    +                     +                       +
    |                     |                       |
    |                     |                       |
    |                     |                       |
    |           1) login and auth                 |
    |  +--------------------------------------->  |
    |                     |                       |
    |                     |                       |
    |                     |                       |
    |           2) return auth code               |
    |  <------------------+--------------------+  |
    |                     |                       |
    |                     |                       |
    |     3) login        |                       |
    |  +--------------->  |                       |
    |                     |                       |
    |                     | 4) get access token   |
    |                     | +-------------------> |
    |                     |                       |
    |                     |                       |
    |                     | 5)return access token |
    |                     | <-------------------+ |
    |                     |                       |
    | 6)login successfully|                       |
    | <-----------------+ |                       |
    |                     |                       |
    |                     |                       |
    |                     |                       |
    +                     +                       +
```

1. 客户端前端向 Auth 服务器请求 `auth code`，通过 `.../oauth/auth` [API](#登录--获取授权码)
2. 登录成功后，Auth 服务器返回 auth code；
3. 前端向后端请求登录；
4. 后端向 Auth 服务器请求 access token，通过 `.../oauth/token` [API](#get-access-token)
5. 验证通过，Auth 服务器返回 access token；
6. 后端生成 token（客户端应用所用的），返回给前端；
7. 登录成功。


#### 获取用户信息

使用 `access token`，通过 `.../auth/api/user` API 获取用户信息。

#### 更新 access token

客户端通过 [refresh token API](#fresh-access-token) `refresh token`，进行 `access token` 的更新。

#### 客户端注册

客户端注册接口（`.../oauth/store`）已恢复为管理员接口。需要新增 OAuth 客户端时，应由管理员审核业务域名与回调地址后，携带管理员 OAuth access token 创建客户端信息。

#### OAuth APIs

##### 登录 & 获取授权码

| Path | Method | Header |
| ---  | ---    | ---    |
| /auth/api/oauth | POST | - |

Query Param:
```
    response_type: code （固定字段）
    client_id:
    token_exp: token过期时间，可选
```

Body Data:
```json
{
    "username": "",
    "password": "" // 密码（base64）
}
```

Response:
```json
{
    "code": "",
    "expired": 0, // 过期时间（s）
}
```

##### Get access token

| Path | Method | Header |
| ---  | ---    | ---    |
| /auth/api/oauth/token | POST | - |

Query Param:
```
    grant_type: authorization_code （固定字段）
    response_type: token （固定字段）
    client_id:
```

Body Data (Forms):
```
    client_secret:
    code: 授权码
```

Response Data:
```json
{
    "access_token": "",
    "access_expired": 0, // 过期时间（s）
    "refresh_token": "",
    "refresh_expired": 0 // 过期时间（s）
}
```

##### Refresh access token

| Path | Method | Header |
| ---  | ---    | ---    |
| /auth/api/oauth/token/refresh | POST | - |

Query Param:
```
    grant_type: refresh_token （固定字段）
    client_id:
```

Body Data (Forms):
```
    client_secret:
    refresh_token:
```

Response Data:
```json
{
    "access_token": "",
    "access_expired": 0, // 过期时间（s）
    "refresh_token": "",
    "refresh_expired": 0 // 过期时间（s）
}
```

##### 客户端注册与存储

| Path | Method | Header |
| ---  | ---    | ---    |
| /auth/api/oauth/store | POST | token |

该接口要求 OAuth access token 对应本地用户，且用户 `role_id = 2` 或角色 permissions 命中 OAuth client 管理权限。登记域名必须是 HTTPS origin，例如 `https://pass.muxixyz.com`；不允许 HTTP、localhost、IP、通配符、路径、query 或 fragment。CAS OAuth 的 `callback_url` 也必须使用 HTTPS，且 origin 必须与客户端登记域名完全一致。

Body Data:
```json
{
    "domain": "" // 域名
}
```

Response Data:
```json
{
    "client_id": "",
    "client_secret": ""
}
```

#### CAS OAuth Callback

当前服务在保留原有“用户名 / 密码 OAuth 授权”流程的同时，也支持基于 CAS 的授权码模式。

客户端需要自行拼接 CAS 登录地址，并将 `service` 参数指向：

```text
/auth/api/oauth/cas/callback?client_id=...&callback_url=...&token_exp=...
```

当 CAS 认证成功后，本认证服务会执行以下步骤：

1. 校验 CAS 返回的 ticket
2. 通过 `user_identities` 将 CAS 用户解析或自动创建为本地用户
3. 以本地 `users.id` 作为 OAuth subject 生成授权码
4. 重定向到 `callback_url?code=...`

## CAS 接入补充说明

为了避免继续把历史 README 的编码问题越改越乱，CAS 适配和本地联调说明已经单独整理到：

[docs/cas-oauth-debug.md](./docs/cas-oauth-debug.md)

文档里包含：

- CAS callback 的真实处理流程
- `cas.server_url` 与 `cas.callback_base_url` 的配置含义
- 本地启动 CAS 与 OAuth 服务的步骤
- 如何拼接 CAS 登录 URL
- 如何从授权码继续换取 `access_token`
- 常见联调报错的排查方法
