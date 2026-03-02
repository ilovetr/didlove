# 爱了么 (DidLove)

<p align="center">
  <img src="miniprogram/assets/icons/icon-sex.svg" alt="爱了么 Logo" width="120" height="120">
</p>

<p align="center">
  <strong>一款专注于性健康管理的微信小程序</strong>
</p>

<p align="center">
  <a href="#功能特性">功能特性</a> •
  <a href="#技术架构">技术架构</a> •
  <a href="#快速开始">快速开始</a> •
  <a href="#项目结构">项目结构</a> •
  <a href="#贡献指南">贡献指南</a>
</p>

---

## 📖 项目简介

**爱了么**是一款专注于性健康管理的微信小程序，旨在帮助用户：

- 📊 记录和管理性生活数据
- 🔒 保护隐私，本地加密存储
- ⚠️ 风险评估与健康管理
- 👥 伴侣关系管理
- 📈 数据统计与分析

## ✨ 功能特性

### 核心功能

| 功能模块 | 描述 | 状态 |
|---------|------|------|
| 📝 记录管理 | 记录性生活、自慰等数据 | ✅ 已完成 |
| 📅 日历视图 | 可视化展示记录日历 | ✅ 已完成 |
| 📊 数据统计 | 月度/年度统计分析 | ✅ 已完成 |
| 👤 伴侣管理 | 管理伴侣信息和关系 | ✅ 已完成 |
| ⚠️ 风险评估 | 性健康风险评估与上报 | ✅ 已完成 |
| 🔒 隐私保护 | 本地加密，脱敏存储 | ✅ 已完成 |
| ☁️ 云同步 | 数据云端备份 | ✅ 已完成 |

### 特色功能

- 🎯 **智能计时**：内置性生活计时器
- 🏷️ **标签系统**：支持场景、姿势、道具等标签
- 📈 **数据可视化**：图表展示统计数据
- 🔐 **应用锁**：支持手势密码保护
- 🌙 **深色模式**：支持深色主题

## 🏗️ 技术架构

### 前端
- **框架**：微信小程序原生开发
- **语言**：JavaScript / WXML / WXSS
- **组件化**：自定义组件开发

### 后端
- **语言**：Go (Golang)
- **框架**：Gin
- **数据库**：PostgreSQL
- **缓存**：Redis
- **部署**：Docker + Kubernetes

### 基础设施
- **容器化**：Docker
- **编排**：Kubernetes
- **反向代理**：Nginx
- **CI/CD**：GitHub Actions

## 🚀 快速开始

### 环境要求

- Node.js >= 14.0.0
- Go >= 1.18
- PostgreSQL >= 13
- Redis >= 6
- Docker (可选)

### 安装步骤

#### 1. 克隆项目

```bash
git clone https://github.com/ilovetr/didlove.git
cd didlove
```

#### 2. 启动后端服务

```bash
# 进入后端目录
cd backend

# 安装依赖
go mod download

# 配置数据库
# 修改 config.yaml 中的数据库连接信息

# 启动服务
go run cmd/api/main.go
```

#### 3. 启动小程序

```bash
# 进入小程序目录
cd miniprogram

# 安装依赖
npm install

# 使用微信开发者工具打开项目
# 导入项目，选择 miniprogram 目录
```

#### 4. 使用 Docker 部署（推荐）

```bash
# 启动所有服务
docker-compose up -d

# 服务将运行在：
# - 小程序：使用微信开发者工具导入
# - 后端API：http://localhost:8080
# - 数据库：localhost:5432
# - Redis：localhost:6379
```

## 📁 项目结构

```
didlove/
├── 📂 backend/                 # 后端服务
│   ├── cmd/api/               # 主程序入口
│   ├── internal/              # 内部包
│   │   ├── config/           # 配置管理
│   │   ├── handler/          # HTTP处理器
│   │   ├── middleware/       # 中间件
│   │   ├── model/            # 数据模型
│   │   ├── repository/       # 数据访问层
│   │   └── service/          # 业务逻辑层
│   ├── pkg/utils/            # 工具包
│   └── deployments/          # 部署配置
│       ├── docker/
│       └── k8s/
│
├── 📂 miniprogram/            # 微信小程序
│   ├── pages/                # 页面
│   │   ├── auth/            # 认证相关
│   │   ├── index/           # 首页
│   │   ├── records/         # 记录管理
│   │   ├── partners/        # 伴侣管理
│   │   ├── risk/            # 风险评估
│   │   └── ...
│   ├── components/          # 自定义组件
│   ├── assets/              # 静态资源
│   └── custom-tab-bar/      # 自定义TabBar
│
├── 📂 docs/                   # 项目文档
│   ├── 01-需求清单.md
│   ├── 02-功能设计.md
│   ├── 03-项目蓝图.md
│   └── ...
│
├── 📂 nginx/                  # Nginx配置
├── docker-compose.yml        # Docker编排
└── README.md                 # 项目说明
```

## 📚 文档

- [需求清单](docs/01-需求清单.md)
- [功能设计](docs/02-功能设计.md)
- [项目蓝图](docs/03-项目蓝图.md)
- [设计规范](docs/04-设计规范.md)
- [API文档](docs/14-详细设计文档.md)

## 🤝 贡献指南

我们欢迎所有形式的贡献，包括但不限于：

- 🐛 报告问题
- 💡 提出新功能建议
- 📝 改进文档
- 🔧 提交代码修复
- ✨ 提交新功能

### 提交代码流程

1. Fork 本仓库
2. 创建特性分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 创建 Pull Request

## 📄 许可证

本项目采用 [MIT](LICENSE) 许可证开源。

## 🙏 致谢

感谢所有为本项目做出贡献的开发者！

## 📞 联系我们

- 项目主页：https://github.com/ilovetr/didlove
- 问题反馈：https://github.com/ilovetr/didlove/issues

---

<p align="center">
  <strong>爱护自己，关爱他人 ❤️</strong>
</p>
