# 苍穹外卖 Go 版本

这是苍穹外卖项目的 Go 语言重写版本，使用 Kratos 微服务框架、GORM ORM 和 Wire 依赖注入。

## 技术栈

- **框架**: [Kratos](https://go-kratos.dev/) - Go 微服务框架
- **ORM**: [GORM](https://gorm.io/) - Go ORM 库
- **依赖注入**: [Wire](https://github.com/google/wire) - Google 的编译时依赖注入工具
- **数据库**: MySQL
- **缓存**: Redis
- **API 协议**: HTTP + gRPC
- **API 文档**: OpenAPI/Swagger

## 项目结构

```
delivery-go/
├── api/                    # API 定义 (protobuf)
│   └── user/v1/           # 用户服务 API
├── cmd/delivery-go/        # 主程序入口
├── configs/                # 配置文件
├── internal/               # 内部代码
│   ├── biz/               # 业务逻辑层
│   ├── conf/              # 配置定义
│   ├── data/              # 数据访问层
│   │   └── model/         # 数据模型 (GORM)
│   ├── server/            # 服务器配置
│   └── service/           # 服务层 (API 实现)
└── third_party/           # 第三方 proto 文件
```

## 快速开始

### 前置要求

- Go 1.21 或更高版本
- MySQL 5.7 或更高版本
- Redis (可选)
- Protocol Buffers 编译器

### 安装依赖

```bash
# 安装 Kratos CLI
go install github.com/go-kratos/kratos/cmd/kratos/v2@latest

# 安装 protoc 插件
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
go install github.com/go-kratos/kratos/cmd/protoc-gen-go-http/v2@latest
go install github.com/go-kratos/kratos/cmd/protoc-gen-go-errors/v2@latest
go install github.com/google/gnostic/cmd/protoc-gen-openapi@latest

# 安装 Wire
go install github.com/google/wire/cmd/wire@latest

# 安装项目依赖
go mod download
```

### 配置

编辑 `configs/config.yaml`:

```yaml
server:
  http:
    addr: 0.0.0.0:8000
    timeout: 1s
  grpc:
    addr: 0.0.0.0:9000
    timeout: 1s
data:
  database:
    driver: mysql
    source: root:root@tcp(127.0.0.1:3306)/sky_take_out?parseTime=True&loc=Local
    max_idle_conns: 10
    max_open_conns: 100
  redis:
    addr: 127.0.0.1:6379
    read_timeout: 0.2s
    write_timeout: 0.2s
    password: ""
    db: 0
auth:
  jwt_secret: "your-secret-key"
  jwt_ttl: 7200s
wechat:
  app_id: "your-app-id"
  app_secret: "your-app-secret"
```

### 数据库迁移

确保你已经创建了数据库 `sky_take_out`，并运行了相应的 SQL 脚本（使用原 Java 项目的数据库脚本）。

### 编译和运行

```bash
# 生成 API 代码
make api

# 生成配置代码
make config

# 生成 Wire 依赖注入代码
make generate

# 编译
make build

# 运行
./bin/delivery-go -conf ./configs
```

或者使用 Makefile 一键运行：

```bash
make run
```

## 开发

### 添加新的 API

1. 在 `api/` 目录下创建新的 proto 文件
2. 运行 `make api` 生成代码
3. 在 `internal/service/` 实现服务接口
4. 在相应的 server 文件中注册服务
5. 运行 `make generate` 重新生成依赖注入代码

### 添加新的数据模型

1. 在 `internal/data/model/` 创建模型文件
2. 实现 GORM 模型和 TableName 方法
3. 在 `internal/data/` 创建对应的 repository
4. 在 `internal/biz/` 创建对应的 usecase
5. 更新 Wire 配置并重新生成

## API 文档

服务启动后，可以通过以下地址访问 API 文档：

- OpenAPI 规范: `http://localhost:8000/q/openapi.yaml`
- Swagger UI: 待集成

## 与原 Java 版本的对比

| 功能 | Java 版本 | Go 版本 |
|------|----------|---------|
| Web 框架 | Spring Boot | Kratos |
| ORM | MyBatis | GORM |
| 依赖注入 | Spring IoC | Wire |
| API 文档 | Knife4j | OpenAPI |
| 配置管理 | application.yml | config.yaml |
| 运行时性能 | JVM | 原生编译 |
| 内存占用 | ~200MB | ~50MB |

## 已实现功能

- [x] Kratos 项目框架搭建
- [x] GORM 数据模型定义 (User, Employee, Category, Orders, AddressBook, ShoppingCart)
- [x] Wire 依赖注入配置
- [x] 用户服务 API (微信登录、获取用户信息)
- [x] 数据库连接池配置
- [x] 配置文件结构

## 待实现功能

- [ ] JWT 认证中间件
- [ ] 微信登录集成
- [ ] 员工管理 API
- [ ] 分类管理 API
- [ ] 菜品管理 API
- [ ] 套餐管理 API
- [ ] 购物车 API
- [ ] 订单管理 API
- [ ] 地址簿 API
- [ ] WebSocket 订单推送
- [ ] 文件上传 (阿里云 OSS / 腾讯云 COS)
- [ ] 数据统计和报表
- [ ] Redis 缓存集成
- [ ] 单元测试
- [ ] 集成测试
- [ ] Docker 支持
- [ ] Kubernetes 部署配置

## 许可证

与原项目保持一致

## 贡献

欢迎提交 Issue 和 Pull Request！

## 参考文档

- [Kratos 文档](https://go-kratos.dev/)
- [GORM 文档](https://gorm.io/)
- [Wire 文档](https://github.com/google/wire/blob/main/docs/guide.md)
