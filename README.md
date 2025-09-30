# 苍穹外卖 (Sky Takeout)

外卖配送管理系统 - 提供 Java 和 Go 两个版本实现

## 项目版本

本项目提供两个技术栈的实现：

### 📦 Java 版本（原始实现）
- **位置**: `sky-server/`, `sky-common/`, `sky-pojo/`
- **框架**: Spring Boot
- **ORM**: MyBatis
- **构建工具**: Maven
- **适用场景**: 企业级 Java 开发

### 🚀 Go 版本（新实现）
- **位置**: `delivery-go/`
- **框架**: Kratos (微服务框架)
- **ORM**: GORM
- **依赖注入**: Wire
- **适用场景**: 高性能微服务、云原生部署

## 快速开始

### Java 版本

```bash
# 编译
mvn clean package

# 运行
java -jar sky-server/target/sky-server-*.jar
```

### Go 版本

```bash
# 进入 Go 项目目录
cd delivery-go

# 编译
make build

# 运行
./bin/delivery-go -conf ./configs
```

详细文档请参考：
- Java 版本：查看各模块的 README
- Go 版本：[delivery-go/README_GO.md](delivery-go/README_GO.md)

## 技术对比

| 特性 | Java 版本 | Go 版本 |
|------|----------|---------|
| 启动时间 | 5-10秒 | 0.1秒 |
| 内存占用 | 200-500MB | 30-50MB |
| 编译产物 | JAR (~50MB) | 单一二进制 (~23MB) |
| 并发模型 | 线程池 | Goroutine |
| 部署方式 | 需要 JVM | 直接运行 |

## 文档

### Go 版本文档
- [使用指南](delivery-go/README_GO.md) - Go 项目使用说明
- [迁移指南](delivery-go/MIGRATION_GUIDE.md) - Java 到 Go 的迁移指南
- [项目总结](delivery-go/PROJECT_SUMMARY.md) - 项目概览和统计

## 功能特性

- 🍕 菜品管理
- 📦 套餐管理
- 👥 员工管理
- 👨‍💼 用户管理
- 🛒 购物车
- 📋 订单管理
- 📍 地址簿
- 💳 支付集成（微信）
- 📊 数据统计

## 分支说明

- `main` - 主分支（Java 版本）
- `go-rewrite` - Go 版本实现

## 开发团队

如有问题或建议，请提交 Issue 或 Pull Request。

## 许可证

请查看 LICENSE 文件
