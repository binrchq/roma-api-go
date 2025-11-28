# ROMA API Go SDK

[![Go Version](https://img.shields.io/badge/Go-1.24+-00ADD8?logo=go&logoColor=white)](https://golang.org/)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Version](https://img.shields.io/badge/version-0.1.0-green.svg)](version.go)

ROMA API 的 Go 语言 SDK，使用 API Key 进行认证。

## 特性

- ✅ 完整的 API 覆盖（资源、用户、角色、系统等）
- ✅ 类型安全的资源操作
- ✅ Option 模式配置客户端
- ✅ 自动 JSON 字段大小写转换
- ✅ 完善的错误处理
- ✅ 零外部依赖（仅使用标准库）

## 安装

```bash
go get binrc.com/roma/roma-api-go
```

## 快速开始

```go
package main

import (
    "fmt"
    "time"
    roma "binrc.com/roma/roma-api-go"
)

func main() {
    // 创建客户端
    client := roma.NewRomaApiClient(roma.RomaApiClientOptions{
        APIKey: "your-api-key",
        Host:   "localhost",
        Port:   6999,
        TLS:    false,
    })
    
    // 或者使用完整配置
    client := roma.NewRomaApiClient(roma.RomaApiClientOptions{
        APIKey:  "your-api-key",
        Host:    "localhost",
        Port:    6999,
        TLS:     false,
        Timeout: 60 * time.Second, // 可选：设置超时时间
    })
    
    // 创建 Linux 资源
    linuxConfig := &roma.LinuxConfig{
        Hostname:    "test-server",
        Port:        22,
        IPv4Pub:     "192.168.1.100",
        Username:    "root",
        Password:    "password123",
        Description: "测试服务器",
    }
    
    err := client.CreateLinux(linuxConfig, "ops", nil)
    if err != nil {
        fmt.Printf("错误: %v\n", err)
        return
    }
    
    // 获取所有 Linux 资源
    linuxs, err := client.GetLinuxs()
    if err != nil {
        fmt.Printf("错误: %v\n", err)
        return
    }
    
    for _, linux := range linuxs {
        fmt.Printf("ID: %d, Hostname: %s\n", linux.ID, linux.Hostname)
    }
}
```

## 客户端配置

```go
client := roma.NewRomaApiClient(roma.RomaApiClientOptions{
    APIKey:     "your-api-key",           // 必需：API 密钥
    Host:       "localhost",              // 必需：服务器地址
    Port:       6999,                     // 必需：服务器端口
    TLS:        false,                    // 必需：是否使用 HTTPS
    Timeout:    60 * time.Second,         // 可选：请求超时时间（默认 30 秒）
    HTTPClient: httpClient,                // 可选：自定义 HTTP 客户端
    BaseURL:    "https://api.example.com", // 可选：自定义基础 URL（会覆盖 host/port/tls）
})
```

**默认值：**
- Host: `localhost`
- Port: `6999`
- TLS: `false`
- Timeout: `30 秒`

## API 方法

### 客户端初始化

```go
client := roma.NewRomaApiClient(apiKey, host, port, tls)
```

参数：
- `apiKey`: API 密钥
- `host`: 服务器地址
- `port`: 服务器端口
- `tls`: 是否使用 HTTPS

### 通用资源操作

```go
// 创建资源
client.CreateResource(resourceType, data, role, spaceID)

// 删除资源
client.DelResource(resourceType, ids)

// 更新资源
client.UpdateResource(resourceType, data, role, spaceID)

// 获取资源列表
client.GetResource(resourceType)

// 通过 ID 获取单个资源
client.GetResourceByID(resourceType, id)

// 获取数据库类型列表
client.GetDatabaseTypes()
```

### Linux 资源操作

```go
// 创建 Linux 资源
client.CreateLinux(config, role, spaceID)

// 删除 Linux 资源
client.DelLinux(id)

// 更新 Linux 资源
client.UpdateLinux(config, role, spaceID)

// 获取单个 Linux 资源
client.GetLinux(id)

// 获取所有 Linux 资源
client.GetLinuxs()
```

### 其他资源类型

支持以下资源类型，每个类型都有类似的方法：

- **Router**: `CreateRouter`, `DelRouter`, `UpdateRouter`, `GetRouter`, `GetRouters`
- **Database**: `CreateDatabase`, `DelDatabase`, `UpdateDatabase`, `GetDatabase`, `GetDatabases`
- **Windows**: `CreateWindows`, `DelWindows`, `UpdateWindows`, `GetWindows`, `GetWindowss`
- **Docker**: `CreateDocker`, `DelDocker`, `UpdateDocker`, `GetDocker`, `GetDockers`
- **Switch**: `CreateSwitch`, `DelSwitch`, `UpdateSwitch`, `GetSwitch`, `GetSwitches`

### 用户管理

```go
// 创建用户
client.CreateUser(req)

// 删除用户
client.DelUser(id)

// 更新用户
client.UpdateUser(id, req)

// 获取单个用户
client.GetUser(id)

// 获取所有用户
client.GetUsers()

// 获取当前用户信息
client.GetCurrentUser()

// 更新当前用户资料
client.UpdateProfile(req)
```

### 角色管理

```go
// 创建角色
client.CreateRole(role)

// 删除角色
client.DelRole(id)

// 更新角色
client.UpdateRole(id, role)

// 获取单个角色
client.GetRole(id)

// 获取所有角色
client.GetRoles()
```

### 系统信息

```go
// 获取系统信息
client.GetSystemInfo()

// 健康检查
client.GetHealth()
```

### API Key 管理

```go
// 创建 API Key
client.CreateApikey(req)

// 删除 API Key
client.DelApikey(id)

// 获取单个 API Key
client.GetApikey(id)

// 获取所有 API Key
client.GetApikeys()
```

### SSH 密钥管理

```go
// 获取当前用户的 SSH 公钥
client.GetMySSHKey()

// 上传 SSH 密钥
client.UploadSSHKey(publicKey)

// 重新生成 SSH 密钥
client.GenerateSSHKey()
```

### 空间管理

```go
// 创建空间
client.CreateSpace(req)

// 获取单个空间
client.GetSpace(id)

// 获取所有空间
client.GetSpaces()

// 添加空间成员
client.AddSpaceMember(spaceID, userID)

// 移除空间成员
client.RemoveSpaceMember(spaceID, userID)
```

### 黑名单管理

```go
// 获取所有黑名单（支持分页）
client.GetAllBlacklists(page, pageSize)

// 添加 IP 到黑名单
client.AddToBlacklist(ip)

// 获取 IP 的黑名单信息
client.GetBlacklistByIP(ip)

// 从黑名单移除 IP
client.RemoveFromBlacklist(ip)

// 获取 IP 信息
client.GetIPInfo(ip)
```

### 日志查询

```go
// 获取访问日志
client.GetAccessLogs(username, resourceType, limit)

// 获取凭证日志
client.GetCredentialLogs(username, limit)

// 获取审计日志
client.GetAuditLogs(username, resourceType, limit)
```

### 资源连接器

```go
// 数据库连接
client.GetDatabaseConnectionInfo(id)
client.ExecuteDatabaseQuery(id, query)

// Docker 连接
client.GetDockerConnectionInfo(id)
client.ExecuteDockerCommand(id, command)

// Windows 连接
client.GetWindowsConnectionInfo(id)

// 路由器连接
client.GetRouterConnectionInfo(id)
client.ExecuteRouterCommand(id, command)

// 交换机连接
client.GetSwitchConnectionInfo(id)
client.ExecuteSwitchCommand(id, command)
```

## 示例

完整示例请参考 `example/main.go`。

