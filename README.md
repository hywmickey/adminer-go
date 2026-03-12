# Adminer-Go

Adminer 的 Go 语言实现 - 一个轻量级数据库管理工具。

## 功能特性

- **多数据库支持**:
  - MySQL / MariaDB
  - PostgreSQL
  - SQLite
  - MS SQL Server

- **数据库管理**:
  - 浏览数据库和表
  - 查看表结构
  - 执行 SQL 查询
  - 导出数据

- **Web 界面**:
  - 简洁现代的 UI
  - 响应式设计
  - 支持深色模式

## 安装

### 从源码构建

```bash
go build -o adminer ./cmd/adminer
```

### 运行

```bash
./adminer
```

服务器默认启动在 `http://localhost:8080`

### 选项

```bash
./adminer -addr :8080
```

### 环境变量

| 变量 | 描述 | 默认值 |
|------|------|--------|
| `SERVER_ADDR` | 服务器监听地址 | `:8080` |
| `SESSION_SECRET` | 会话密钥 | `change-me-in-production` |

## 项目结构

```
adminer-go/
├── cmd/adminer/          # 应用程序入口
├── pkg/
│   ├── database/         # 数据库驱动接口和实现
│   │   ├── driver.go     # 驱动接口定义
│   │   ├── mysql/        # MySQL 驱动
│   │   ├── pgsql/        # PostgreSQL 驱动
│   │   ├── sqlite/       # SQLite 驱动
│   │   └── mssql/        # MS SQL Server 驱动
│   ├── handlers/         # HTTP 处理器
│   ├── ui/               # HTML 模板
│   └── models/           # 数据模型
└── internal/config/      # 配置管理
```

## 架构

项目采用清晰的分层架构：

1. **数据库层** (`pkg/database/`):
   - `Driver` 接口定义通用数据库操作
   - 每种数据库类型实现此接口
   - 驱动在包初始化时注册

2. **HTTP 层** (`pkg/handlers/`):
   - 处理 HTTP 请求
   - 管理数据库连接
   - 渲染 HTML 模板

3. **UI 层** (`pkg/ui/templates/`):
   - 各页面的 HTML 模板
   - 响应式 CSS 设计

## 使用方法

1. 在浏览器中打开 `http://localhost:8080`
2. 选择数据库系统（MySQL、PostgreSQL、SQLite、MSSQL）
3. 输入服务器地址和凭据
4. 浏览数据库和表
5. 执行 SQL 查询

## 许可证

Apache License 2.0

## 致谢

基于 [Adminer](https://www.adminer.org/) by Jakub Vrana
