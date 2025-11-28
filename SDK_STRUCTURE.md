# SDK 结构说明

## 文件组织

### 核心文件
- `client.go` - 客户端核心，包含初始化、配置选项和基础 HTTP 请求方法
- `errors.go` - 错误类型定义
- `version.go` - 版本信息
- `util.go` - 工具函数（JSON 大小写转换）
- `model.go` - 所有数据模型定义

### 功能模块文件
- `resource.go` - 通用资源操作方法
- `resource_linux.go` - Linux 资源方法
- `resource_router.go` - Router 资源方法
- `resource_database.go` - Database 资源方法
- `resource_windows.go` - Windows 资源方法
- `resource_docker.go` - Docker 资源方法
- `resource_switch.go` - Switch 资源方法
- `user.go` - 用户管理
- `role.go` - 角色管理
- `system.go` - 系统信息
- `apikey.go` - API Key 管理
- `sshkey.go` - SSH 密钥管理
- `space.go` - 空间管理
- `blacklist.go` - 黑名单管理
- `log.go` - 日志查询
- `connector.go` - 资源连接器

### 文档和配置
- `README.md` - 使用文档
- `CHANGELOG.md` - 版本变更记录
- `LICENSE` - MIT 许可证
- `.gitignore` - Git 忽略文件
- `go.mod` - Go 模块定义
- `example/main.go` - 示例代码

## 符合标准 SDK 的要求

✅ **包结构清晰** - 按功能模块组织文件
✅ **Option 模式** - 使用函数式选项配置客户端
✅ **类型安全** - 强类型的资源操作
✅ **错误处理** - 自定义错误类型
✅ **版本管理** - 版本号定义
✅ **文档完整** - README、CHANGELOG、示例代码
✅ **许可证** - MIT 许可证
✅ **零依赖** - 仅使用 Go 标准库
✅ **代码规范** - 符合 Go 代码规范

## 使用方式

```go
import roma "binrc.com/roma/roma-api-go"

client := roma.NewRomaApiClient(
    roma.WithAPIKey("your-api-key"),
    roma.WithHost("localhost"),
    roma.WithPort(6999),
    roma.WithTLS(false),
)
```

