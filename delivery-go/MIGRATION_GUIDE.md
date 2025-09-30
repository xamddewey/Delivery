# 项目重写说明 - Go 版本

## 概述

本文档说明了将苍穹外卖（Sky Takeout）项目从 Java Spring Boot 重写为 Go 语言版本的实现细节。

## 技术选型对比

| 组件 | Java 版本 | Go 版本 |
|------|----------|---------|
| **Web 框架** | Spring Boot | Kratos (bilibili 开源微服务框架) |
| **ORM** | MyBatis | GORM |
| **依赖注入** | Spring IoC Container | Wire (Google 编译时 DI) |
| **API 定义** | RESTful + Swagger | Protocol Buffers + HTTP/gRPC |
| **配置管理** | application.yml | config.yaml |
| **数据库** | MySQL | MySQL (保持一致) |
| **缓存** | Redis | Redis (保持一致) |

## 项目结构

### Go 版本目录结构

```
delivery-go/
├── api/                    # API 定义（使用 Protocol Buffers）
│   ├── helloworld/v1/     # 示例服务（可删除）
│   └── user/v1/           # 用户服务 API
│       ├── user.proto     # Protobuf 定义
│       ├── user.pb.go     # 生成的 Go 代码
│       ├── user_grpc.pb.go # 生成的 gRPC 代码
│       └── user_http.pb.go # 生成的 HTTP 代码
├── cmd/delivery-go/       # 应用程序入口
│   ├── main.go            # 主函数
│   ├── wire.go            # Wire 配置
│   └── wire_gen.go        # Wire 生成的代码
├── configs/               # 配置文件
│   └── config.yaml        # 主配置文件
├── internal/              # 内部代码（不对外暴露）
│   ├── biz/              # 业务逻辑层
│   │   ├── biz.go        # 业务层 Provider
│   │   └── user.go       # 用户业务逻辑
│   ├── conf/             # 配置定义
│   │   ├── conf.proto    # 配置结构定义
│   │   └── conf.pb.go    # 生成的配置代码
│   ├── data/             # 数据访问层
│   │   ├── data.go       # 数据层初始化
│   │   ├── user.go       # 用户仓储实现
│   │   └── model/        # GORM 数据模型
│   │       ├── user.go
│   │       ├── employee.go
│   │       ├── category.go
│   │       ├── orders.go
│   │       └── common.go
│   ├── server/           # 服务器配置
│   │   ├── http.go       # HTTP 服务器
│   │   ├── grpc.go       # gRPC 服务器
│   │   └── server.go     # 服务器 Provider
│   └── service/          # 服务层（API 实现）
│       ├── service.go    # 服务层 Provider
│       └── user.go       # 用户服务实现
└── third_party/          # 第三方 proto 文件
```

### Java 版本目录结构对比

```
Java 项目：
sky-server/src/main/java/com/sky/
├── controller/           # 控制器层（对应 Go 的 service）
├── service/             # 服务层（对应 Go 的 biz）
├── mapper/              # MyBatis Mapper（对应 Go 的 data）
├── entity/              # 实体类（对应 Go 的 model）
├── config/              # 配置类
└── ...

Go 项目：
delivery-go/internal/
├── service/             # API 实现（对应 Java 的 controller）
├── biz/                 # 业务逻辑（对应 Java 的 service）
├── data/                # 数据访问（对应 Java 的 mapper）
│   └── model/          # 数据模型（对应 Java 的 entity）
└── conf/               # 配置定义
```

## 架构分层

### Kratos 分层架构

```
┌─────────────────┐
│   API (Proto)   │ ← Protocol Buffers 定义
├─────────────────┤
│    Service      │ ← HTTP/gRPC 处理，调用 Biz
├─────────────────┤
│      Biz        │ ← 业务逻辑，使用 Repo 接口
├─────────────────┤
│      Data       │ ← 仓储实现，使用 GORM
├─────────────────┤
│   Database      │ ← MySQL
└─────────────────┘
```

## 已实现功能

### 1. 数据模型（GORM）

已创建以下 GORM 模型：

- **User** (`internal/data/model/user.go`) - 用户表
- **Employee** (`internal/data/model/employee.go`) - 员工表
- **Category** (`internal/data/model/category.go`) - 分类表
- **Orders** (`internal/data/model/orders.go`) - 订单表
- **OrderDetail** (`internal/data/model/orders.go`) - 订单明细表
- **AddressBook** (`internal/data/model/common.go`) - 地址簿表
- **ShoppingCart** (`internal/data/model/common.go`) - 购物车表

每个模型都实现了：
- GORM 字段标签（column, primaryKey, autoCreateTime 等）
- JSON 序列化标签
- TableName() 方法指定表名

### 2. 用户服务 API

在 `api/user/v1/user.proto` 定义了：

- **WxLogin** - 微信登录接口
  - 请求：code (微信授权码)
  - 响应：id, openid, token
  
- **GetUserInfo** - 获取用户信息接口
  - 请求：无（从 JWT 获取）
  - 响应：id, openid, name, phone, sex, avatar

### 3. 数据访问层

`internal/data/user.go` 实现了 UserRepo 接口：

- `CreateUser` - 创建用户
- `GetUserByOpenid` - 根据 openid 查询用户
- `GetUserByID` - 根据 ID 查询用户

### 4. 业务逻辑层

`internal/biz/user.go` 实现了用户业务逻辑：

- `WxLogin` - 处理微信登录逻辑
  - 调用微信 API 获取 openid（待实现）
  - 查询用户是否存在
  - 不存在则自动注册
  - 返回用户信息

- `GetUserByID` - 获取用户信息

### 5. Wire 依赖注入

配置文件位于 `cmd/delivery-go/wire.go`，包含：

```go
wire.Build(
    server.ProviderSet,   // HTTP/gRPC 服务器
    data.ProviderSet,     // 数据层（DB + 仓储）
    biz.ProviderSet,      // 业务逻辑层
    service.ProviderSet,  // 服务层
    newApp               // 应用构建
)
```

运行 `wire` 命令会生成 `wire_gen.go`，自动完成依赖注入。

### 6. 配置管理

在 `configs/config.yaml` 中配置：

- HTTP/gRPC 服务器地址和超时
- MySQL 数据库连接
- Redis 连接
- JWT 密钥和过期时间
- 微信小程序 AppID 和 Secret

配置结构在 `internal/conf/conf.proto` 中定义。

## 使用指南

### 编译

```bash
cd delivery-go
make build
```

生成的二进制文件位于 `bin/delivery-go`。

### 运行

```bash
cd delivery-go
./bin/delivery-go -conf ./configs
```

服务将在以下端口启动：
- HTTP: 8000
- gRPC: 9000

### 开发流程

1. **添加新的 API**
   ```bash
   # 1. 在 api/xxx/v1/ 创建 proto 文件
   # 2. 生成代码
   make api
   # 3. 实现 service
   # 4. 重新生成 wire
   make generate
   ```

2. **添加新的数据模型**
   ```bash
   # 1. 在 internal/data/model/ 创建模型
   # 2. 在 internal/data/ 创建仓储
   # 3. 在 internal/biz/ 创建业务逻辑
   # 4. 更新 Wire 配置
   # 5. 重新生成
   make generate
   ```

## 性能对比

| 指标 | Java (Spring Boot) | Go (Kratos) |
|------|-------------------|-------------|
| 启动时间 | ~5-10 秒 | ~0.1 秒 |
| 内存占用 | ~200-500 MB | ~30-50 MB |
| 编译产物 | JAR (~50MB) | 单一二进制 (~20MB) |
| 部署方式 | 需要 JVM | 直接运行 |
| 并发性能 | 良好 | 优秀 |

## 待完成功能

1. **认证和授权**
   - [ ] JWT 中间件
   - [ ] 微信登录完整流程
   - [ ] 权限验证

2. **核心业务 API**
   - [ ] 员工管理
   - [ ] 分类管理
   - [ ] 菜品管理
   - [ ] 套餐管理
   - [ ] 购物车
   - [ ] 订单管理
   - [ ] 地址簿

3. **高级功能**
   - [ ] WebSocket 订单推送
   - [ ] 文件上传（阿里云/腾讯云）
   - [ ] 数据报表
   - [ ] Redis 缓存

4. **测试和部署**
   - [ ] 单元测试
   - [ ] 集成测试
   - [ ] Docker 镜像
   - [ ] Kubernetes 配置

## 迁移建议

如果要完全迁移到 Go 版本，建议：

1. **数据库保持不变** - 使用相同的 MySQL 数据库
2. **分阶段迁移** - 先迁移核心 API，逐步替换
3. **并行运行** - 可以 Go 和 Java 版本同时运行，通过负载均衡逐步切换
4. **性能测试** - 迁移前后进行压力测试对比

## 总结

Go 版本的主要优势：
- ✅ 更低的资源占用
- ✅ 更快的启动速度
- ✅ 单一二进制部署
- ✅ 优秀的并发性能
- ✅ 强类型 API 定义（Protobuf）
- ✅ 编译时依赖注入（Wire）

适用场景：
- 微服务架构
- 高并发场景
- 容器化部署
- 资源受限环境
