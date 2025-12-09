# rapid-go

一个基于Go语言开发的快速开发模板，采用现代化的架构设计和最佳实践，帮助开发者快速构建高性能、可扩展的Web应用程序。

## 🚀 特性

- **现代化架构**：采用分层架构设计，代码结构清晰，易于维护和扩展
- **依赖注入**：使用Google Wire进行依赖注入，降低组件间的耦合度
- **JWT认证**：完整的JWT认证体系，支持访问令牌和刷新令牌机制
- **数据库支持**：支持MySQL、PostgreSQL和SQLite多种数据库
- **缓存支持**：集成Redis缓存，提升应用性能
- **日志系统**：使用Zap日志库，支持文件日志和控制台输出
- **配置管理**：使用Viper进行配置管理，支持多环境配置
- **API文档**：RESTful API设计，支持版本控制
- **中间件支持**：CORS、认证等中间件，开箱即用
- **Docker支持**：提供Docker配置，便于容器化部署

## 📁 项目结构

```
rapid-go/
├── cmd/                    # 应用程序入口
│   ├── server/            # 服务器入口
│   │   ├── main.go        # 主程序入口
│   │   └── wire/          # Wire依赖注入配置
│   └── migration/        # 数据库迁移脚本
│       └── main.go        # 迁移脚本入口
├── configs/               # 配置文件
│   └── config.yaml        # 应用配置
├── internal/              # 内部包
│   ├── common/            # 通用组件
│   │   ├── ecode/         # 错误码定义
│   │   └── response/      # 响应处理
│   ├── dto/               # 数据传输对象
│   ├── handler/           # HTTP处理器
│   ├── middleware/        # 中间件
│   ├── model/             # 数据模型
│   ├── repository/        # 数据访问层
│   ├── router/            # 路由配置
│   ├── server/            # 服务器实例
│   └── service/           # 业务逻辑层
├── pkg/                   # 公共包
│   ├── app/               # 应用程序核心
│   ├── infra/             # 基础设施
│   │   ├── config/        # 配置管理
│   │   ├── db/            # 数据库连接
│   │   ├── engine/        # 引擎封装
│   │   ├── logger/        # 日志组件
│   │   └── redis/         # Redis连接
│   ├── server/            # 服务器实现
│   │   └── http/          # HTTP服务器
│   └── util/              # 工具包
│       ├── jwt/           # JWT工具
│       └── password/      # 密码工具
├── storage/               # 存储目录
│   └── logs/              # 日志文件
├── docker-compose.yaml    # Docker编排文件
├── go.mod                 # Go模块定义
├── go.sum                 # Go模块校验
├── LICENSE                # 许可证
├── Makefile               # 构建脚本
└── README.md              # 项目说明
```

## 🛠️ 技术栈

- **Web框架**：Gin
- **ORM**：GORM
- **数据库**：MySQL/PostgreSQL/SQLite
- **缓存**：Redis
- **日志**：Zap
- **配置**：Viper
- **依赖注入**：Google Wire
- **认证**：JWT
- **容器化**：Docker

## 🚀 快速开始

### 1. 克隆项目

```bash
git clone https://github.com/Wexyuan/rapid-go.git
cd rapid-go
```

### 2. 下载依赖

```bash
go mod download
```

### 3. 启动Docker服务

```bash
# 启动所有服务
docker-compose up -d

# 查看服务状态
docker-compose ps
```

### 4. 执行数据库迁移

```bash
# 执行数据库迁移和初始化用户
make migrate
```

### 5. 启动应用

```bash
# 生成依赖并运行
make run

# 或者分步执行
make wire
go run ./cmd/server
```

### 默认用户信息

迁移脚本会自动创建以下用户：

- **管理员用户**
  - 邮箱: admin@rapid-go.com
  - 密码: admin123456

- **测试用户**
  - 邮箱: user@rapid-go.com
  - 密码: 123456

## 📖 API文档

### 认证接口

#### 用户注册

```http
POST /api/v1/auth/register
Content-Type: application/json

{
  "email": "user@example.com",
  "password": "password123"
}
```

#### 用户登录

```http
POST /api/v1/auth/login
Content-Type: application/json

{
  "email": "user@example.com",
  "password": "password123"
}
```

#### 刷新令牌

```http
POST /api/v1/auth/refresh
Authorization: Bearer <access_token>
X-Refresh-Token: <refresh_token>
```

#### 用户登出

```http
POST /api/v1/auth/logout
Authorization: Bearer <access_token>
```

#### 获取用户信息

```http
GET /api/v1/auth/user
Authorization: Bearer <access_token>
```

#### 更新用户信息

```http
PUT /api/v1/auth/user
Authorization: Bearer <access_token>
Content-Type: application/json

{
  "nickname": "新昵称",
  "avatar": "头像URL"
}
```

### 健康检查

```http
GET /health
```

## 🛠️ 开发指南

### 添加新的API

1. 在`internal/model`中定义数据模型
2. 在`internal/dto`中定义请求和响应DTO
3. 在`internal/repository`中实现数据访问层
4. 在`internal/service`中实现业务逻辑层
5. 在`internal/handler`中实现HTTP处理器
6. 在`internal/router`中注册路由

### 依赖注入

项目使用Google Wire进行依赖注入，修改依赖关系后需要重新生成：

```bash
make wire
```

### 代码规范

- 遵循Go官方代码规范
- 使用gofmt格式化代码
- 使用golint检查代码质量
- 编写单元测试

## 📝 更新日志

### v1.0.0

- 初始版本发布
- 实现用户认证系统
- 支持JWT令牌机制
- 集成MySQL和Redis
- 提供Docker支持

---

⭐ 如果这个项目对你有帮助，请给它一个星标！