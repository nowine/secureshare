# SecureShare 任务清单 (重构版)

**项目:** SecureShare 文件共享平台  
**创建日期:** 2026-03-13  
**版本:** v2.0 - 基于功能的任务编排  
**状态:** 规划中

---

## 设计理念

**核心改变：** 从"先全部做后端再做前端"改为"前后端并行、小步迭代"

- 每个阶段同时包含前端和后端开发
- 每个阶段结束都能独立部署验证
- 问题可快速定位到具体功能模块

---

## 阶段总览

| 阶段 | 主题 | 交付物 | 预计工时 |
|------|------|--------|----------|
| Phase 1 | 开发环境与项目骨架 | 空的容器化前后端项目 + 构建工具 | 3h |
| Phase 2 | 文件列表与下载 | 可浏览/下载文件的前后端 | 6h |
| Phase 3 | 文件上传 | 可上传文件，集成到列表 | 5h |
| Phase 4 | Markdown 预览 | .md 文件在线预览 | 3h |
| Phase 5 | 登录与权限 | 完整的权限保护 | 4h |
| **总计** | | | **21h** |

---

## Phase 1: 开发环境与项目骨架

**目标：** 建立可运行的空项目骨架 + 容器化构建工具

### TASK-101: 后端项目骨架
- **描述:** 创建 Go 后端项目结构
- **验收标准:**
  - [ ] `go mod init secureshare` 完成
  - [ ] 目录结构: cmd/, internal/, pkg/
  - [ ] `go run cmd/server/main.go` 可启动 (监听 :8080)
  - [ ] `/health` 端点返回 200
  - [ ] Git 仓库初始化
- **预计工时:** 0.5h
- **依赖:** 无
- **Git 分支:** `feature/TASK-101-backend-scaffold`
- **参考:**
  - 入口+路由: `secureshare/src/backend/cmd/server/main.go:1-200`
  - Gin 初始化: `secureshare/src/backend/cmd/server/main.go:88-100`
  - /health 端点: `secureshare/src/backend/cmd/server/main.go:105-110`

### TASK-102: 前端项目骨架
- **描述:** 创建 Vue 3 前端项目
- **验收标准:**
  - [ ] `npm create vue@latest` 完成 (Vue 3 + TypeScript)
  - [ ] Tailwind CSS 配置完成
  - [ ] `npm run dev` 可启动开发服务器
  - [ ] 页面显示 "Hello SecureShare"
- **预计工时:** 0.5h
- **依赖:** 无
- **Git 分支:** `feature/TASK-102-frontend-scaffold`
- **参考:**
  - Vite 配置: `secureshare/frontend/vite.config.js`
  - Tailwind 配置: `secureshare/frontend/tailwind.config.js`
  - main.js 入口: `secureshare/frontend/src/main.js`
  - App.vue 模板: `secureshare/frontend/src/App.vue`

### TASK-103: 容器化构建工具
- **描述:** 创建命令行工具，构建并部署前后端容器
- **验收标准:**
  - [ ] 后端 Dockerfile (多阶段构建)
  - [ ] 前端 Dockerfile (构建 + Nginx)
  - [ ] docker-compose.yml 开发环境
  - [ ] 构建脚本: `./build.sh` 构建镜像
  - [ ] 部署脚本: `./deploy.sh` 启动容器
  - [ ] 本地 `podman build` 成功
  - [ ] `podman-compose up -d` 启动成功
- **预计工时:** 2h
- **依赖:** TASK-101, TASK-102
- **Git 分支:** `feature/TASK-103-dev-tools`
- **说明:** 这是方便后续持续集成的关键工具
- **参考:**
  - 后端 Dockerfile: `secureshare/src/backend/Dockerfile`
  - 前端 Dockerfile: `secureshare/frontend/Dockerfile`

---

## Phase 2: 文件列表与下载

**目标：** 可浏览目录结构并下载文件

### TASK-201: 后端 - 文件列表 API
- **描述:** 实现目录浏览 API
- **验收标准:**
  - [ ] GET /api/files/list?path=xxx
  - [ ] 返回文件和子目录列表
  - [ ] 包含文件元数据 (name, size, isDir, modified)
  - [ ] 支持 `..` 返回上级目录
  - [ ] 路径安全验证 (防止路径遍历)
  - [ ] 单元测试
- **预计工时:** 1.5h
- **依赖:** TASK-101
- **Git 分支:** `feature/TASK-201-file-list`
- **参考:**
  - 文件服务核心: `secureshare/src/backend/internal/services/file_service.go:1-150`
  - 路径安全验证: `secureshare/src/backend/pkg/utils/sanitize.go`
  - 列表 API Handler: `secureshare/src/backend/internal/handlers/files.go:50-100`

### TASK-202: 后端 - 文件下载 API
- **描述:** 实现文件下载 API
- **验收标准:**
  - [ ] GET /api/files/download/:path
  - [ ] 正确的 Content-Type
  - [ ] Content-Disposition: attachment
  - [ ] 路径安全验证
  - [ ] 文件不存在返回 404
  - [ ] 单元测试
- **预计工时:** 1.5h
- **依赖:** TASK-201
- **Git 分支:** `feature/TASK-202-file-download`
- **参考:**
  - 下载 Handler: `secureshare/src/backend/internal/handlers/files.go:150-220`
  - 文件服务: `secureshare/src/backend/internal/services/file_service.go:200-300`

### TASK-203: 前端 - 文件列表页面
- **描述:** 实现文件列表展示界面
- **验收标准:**
  - [ ] 显示文件和目录列表
  - [ ] 图标区分文件类型 (文件夹/文件)
  - [ ] 显示文件大小和修改时间
  - [ ] 点击目录进入子目录
  - [ ] 面包屑导航
  - [ ] 点击文件触发下载
  - [ ] Vite 代理配置后端 API
- **预计工时:** 2h
- **依赖:** TASK-102, TASK-201
- **Git 分支:** `feature/TASK-203-frontend-file-list`
- **参考:**
  - 文件列表页面: `secureshare/frontend/src/views/FilesView.vue` (全文件 ~469行)
  - 文件 API 调用: `secureshare/frontend/src/api/files.ts`
  - 文件 Store: `secureshare/frontend/src/stores/files.ts`
  - Vite 代理: `secureshare/frontend/vite.config.js`

### TASK-204: 部署验证 - Phase 2
- **描述:** 部署 Phase 2 功能并验证
- **验收标准:**
  - [ ] 容器构建成功
  - [ ] 前端可访问
  - [ ] 文件列表功能正常
  - [ ] 文件下载功能正常
  - [ ] 提交并合并到 develop
- **预计工时:** 1h
- **依赖:** TASK-202, TASK-203, TASK-103
- **Git 分支:** `feature/TASK-204-phase2-deploy`

---

## Phase 3: 文件上传

**目标：** 可上传文件，集成到列表中

### TASK-301: 后端 - 文件上传 API
- **描述:** 实现文件上传 API
- **验收标准:**
  - [ ] POST /api/files/upload
  - [ ] 支持 form-data 上传
  - [ ] 支持目录参数 (创建子目录)
  - [ ] 文件类型白名单验证
  - [ ] 文件大小限制 (可配置)
  - [ ] 路径遍历防护
  - [ ] 单元测试
- **预计工时:** 2h
- **依赖:** TASK-201
- **Git 分支:** `feature/TASK-301-file-upload`
- **参考:**
  - 上传 Handler: `secureshare/src/backend/internal/handlers/files.go:1-50`
  - 上传服务逻辑: `secureshare/src/backend/internal/services/file_service.go:300-450`
  - 文件类型验证: `secureshare/src/backend/internal/services/file_service.go:50-80`

### TASK-302: 前端 - 文件上传组件
- **描述:** 实现文件上传界面
- **验收标准:**
  - [ ] 文件选择器按钮
  - [ ] 拖拽上传支持
  - [ ] 上传进度显示
  - [ ] 上传成功/失败提示
  - [ ] 上传完成后刷新列表
  - [ ] 支持新建目录
- **预计工时:** 2h
- **依赖:** TASK-203, TASK-301
- **Git 分支:** `feature/TASK-302-frontend-upload`
- **参考:**
  - 上传组件: `secureshare/frontend/src/components/FileUploader.vue`
  - 上传 API: `secureshare/frontend/src/api/files.ts:50-100`

### TASK-303: 部署验证 - Phase 3
- **描述:** 部署 Phase 3 功能并验证
- **验收标准:**
  - [ ] 容器构建成功
  - [ ] 上传功能正常
  - [ ] 上传后列表自动刷新
  - [ ] 提交并合并到 develop
- **预计工时:** 1h
- **依赖:** TASK-301, TASK-302
- **Git 分支:** `feature/TASK-303-phase3-deploy`

---

## Phase 4: Markdown 预览

**目标：** 在线预览 .md 文件

### TASK-401: 后端 - Markdown 渲染 API
- **描述:** 实现 Markdown 服务端渲染
- **验收标准:**
  - [ ] GET /api/markdown/render?path=xxx
  - [ ] Goldmark 渲染 Markdown 为 HTML
  - [ ] 代码高亮支持
  - [ ] 文件不存在返回 404
  - [ ] 单元测试
- **预计工时:** 1.5h
- **依赖:** TASK-202
- **Git 分支:** `feature/TASK-401-markdown-render`
- **参考:**
  - Markdown Handler: `secureshare/src/backend/internal/handlers/markdown.go`

### TASK-402: 前端 - Markdown 预览组件
- **描述:** 实现 Markdown 预览界面
- **验收标准:**
  - [ ] 点击 .md 文件打开预览
  - [ ] 服务端返回的 HTML 渲染
  - [ ] Mermaid 图表渲染 (客户端)
  - [ ] 代码高亮样式
  - [ ] 返回按钮
  - [ ] 组件测试
- **预计工时:** 1.5h
- **依赖:** TASK-203, TASK-401
- **Git 分支:** `feature/TASK-402-frontend-markdown`
- **参考:**
  - Markdown 页面: `secureshare/frontend/src/views/MarkdownPreviewView.vue`
  - Markdown 组件: `secureshare/frontend/src/components/MarkdownViewer.vue`
  - Markdown API: `secureshare/frontend/src/api/markdown.ts`

### TASK-403: 部署验证 - Phase 4
- **描述:** 部署 Phase 4 功能并验证
- **验收标准:**
  - [ ] 容器构建成功
  - [ ] Markdown 预览正常
  - [ ] 提交并合并到 develop
- **预计工时:** 1h
- **依赖:** TASK-401, TASK-402
- **Git 分支:** `feature/TASK-403-phase4-deploy`

---

## Phase 5: 登录与权限

**目标：** 保护所有页面，只有登录后才可访问

### TASK-501: 后端 - 用户认证
- **描述:** 实现认证服务
- **验收标准:**
  - [ ] 首次启动自动创建管理员账户 (环境变量)
  - [ ] POST /api/auth/login
  - [ ] JWT Token 生成与验证
  - [ ] 密码 bcrypt 哈希
  - [ ] 登录失败限制 (5次/15分钟)
  - [ ] 单元测试
- **预计工时:** 2h
- **依赖:** TASK-101
- **Git 分支:** `feature/TASK-501-auth-service`
- **参考:**
  - JWT 工具: `secureshare/src/backend/pkg/jwt/jwt.go`
  - 认证服务: `secureshare/src/backend/internal/services/auth_service.go`
  - 认证 Handler: `secureshare/src/backend/internal/handlers/auth.go`
  - 速率限制: `secureshare/src/backend/internal/middleware/ratelimit.go` (如有)

### TASK-502: 后端 - 认证中间件
- **描述:** 保护 API 路由
- **验收标准:**
  - [ ] Auth 中间件验证 JWT
  - [ ] 未认证返回 401
  - [ ] 白名单: /health, /api/auth/login
  - [ ] 单元测试
- **预计工时:** 1h
- **依赖:** TASK-501
- **Git 分支:** `feature/TASK-502-auth-middleware`
- **参考:**
  - 认证中间件: `secureshare/src/backend/internal/middleware/auth.go`
  - 安全中间件: `secureshare/src/backend/internal/middleware/security.go`

### TASK-503: 前端 - 登录页面
- **描述:** 实现登录界面
- **验收标准:**
  - [ ] 登录表单 (用户名 + 密码)
  - [ ] 表单验证
  - [ ] 登录成功跳转文件列表
  - [ ] 登录失败显示错误
  - [ ] Token 存储 localStorage
- **预计工时:** 1h
- **依赖:** TASK-102, TASK-501
- **Git 分支:** `feature/TASK-503-login-page`
- **参考:**
  - 登录页面: `secureshare/frontend/src/views/LoginView.vue`
  - 认证 API: `secureshare/frontend/src/api/auth.ts`
  - 认证 Store: `secureshare/frontend/src/stores/auth.ts`

### TASK-504: 前端 - 路由守卫
- **描述:** 保护前端页面
- **验收标准:**
  - [ ] 未登录重定向登录页
  - [ ] 已登录访问登录页重定向首页
  - [ ] Token 过期自动登出
  - [ ] 登出功能
- **预计工时:** 1h
- **依赖:** TASK-503
- **Git 分支:** `feature/TASK-504-auth-guard`
- **参考:**
  - 路由配置: `secureshare/frontend/src/router/index.ts`
  - 认证 Store: `secureshare/frontend/src/stores/auth.ts`

### TASK-505: 部署验证 - Phase 5 (最终)
- **描述:** 部署完整功能并验证
- **验收标准:**
  - [ ] 容器构建成功
  - [ ] 未登录无法访问文件列表
  - [ ] 登录后可正常使用
  - [ ] 提交并合并到 develop
  - [ ] 最终部署验证
- **预计工时:** 1h
- **依赖:** TASK-502, TASK-503, TASK-504
- **Git 分支:** `feature/TASK-505-final-deploy`

---

## 可重用代码清单

### 后端 (Go)

| 组件 | 文件位置 | 行数 | 复用建议 |
|------|----------|------|----------|
| 主入口+路由 | `secureshare/src/backend/cmd/server/main.go` | ~200 | 直接参考 |
| JWT 工具 | `secureshare/src/backend/pkg/jwt/jwt.go` | ~100 | 直接复制 |
| 认证服务 | `secureshare/src/backend/internal/services/auth_service.go` | ~150 | 直接参考 |
| 认证 Handler | `secureshare/src/backend/internal/handlers/auth.go` | ~100 | 直接参考 |
| 认证中间件 | `secureshare/src/backend/internal/middleware/auth.go` | ~80 | 直接参考 |
| 安全中间件 | `secureshare/src/backend/internal/middleware/security.go` | ~50 | 直接复制 |
| 文件服务 | `secureshare/src/backend/internal/services/file_service.go` | ~470 | 核心逻辑复用 |
| 文件 Handler | `secureshare/src/backend/internal/handlers/files.go` | ~270 | 直接参考 |
| Markdown Handler | `secureshare/src/backend/internal/handlers/markdown.go` | ~80 | 直接参考 |
| 路径安全 | `secureshare/src/backend/pkg/utils/sanitize.go` | ~50 | 直接复制 |
| 数据库 | `secureshare/src/backend/internal/database/database.go` | ~100 | 直接参考 |

### 前端 (Vue 3)

| 组件 | 文件位置 | 行数 | 复用建议 |
|------|----------|------|----------|
| 登录页面 | `secureshare/frontend/src/views/LoginView.vue` | ~150 | 直接参考 |
| 文件列表 | `secureshare/frontend/src/views/FilesView.vue` | ~470 | 核心参考 |
| 上传组件 | `secureshare/frontend/src/components/FileUploader.vue` | ~200 | 直接参考 |
| Markdown 预览 | `secureshare/frontend/src/views/MarkdownPreviewView.vue` | ~150 | 直接参考 |
| Markdown 组件 | `secureshare/frontend/src/components/MarkdownViewer.vue` | ~100 | 直接参考 |
| 认证 API | `secureshare/frontend/src/api/auth.ts` | ~50 | 直接复制 |
| 文件 API | `secureshare/frontend/src/api/files.ts` | ~150 | 直接参考 |
| Markdown API | `secureshare/frontend/src/api/markdown.ts` | ~30 | 直接复制 |
| 认证 Store | `secureshare/frontend/src/stores/auth.ts` | ~80 | 直接参考 |
| 文件 Store | `secureshare/frontend/src/stores/files.ts` | ~100 | 直接参考 |
| 路由配置 | `secureshare/frontend/src/router/index.ts` | ~45 | 直接参考 |
| Vite 配置 | `secureshare/frontend/vite.config.js` | ~30 | 直接参考 |
| Tailwind 配置 | `secureshare/frontend/tailwind.config.js` | ~30 | 直接参考 |

### 基础设施

| 组件 | 文件位置 | 复用建议 |
|------|----------|----------|
| 后端 Dockerfile | `secureshare/src/backend/Dockerfile` | 直接复制 |
| 前端 Dockerfile | `secureshare/frontend/Dockerfile` | 参考 |

---

## 任务依赖图

```
Phase 1: 开发环境
  TASK-101 ─┐
  TASK-102 ─┼─> TASK-103

Phase 2: 文件列表与下载
  TASK-101 ─> TASK-201 ─> TASK-202 ─┬─> TASK-204
  TASK-102 ─> TASK-203 ──────────────┘

Phase 3: 文件上传
  TASK-201 ─> TASK-301 ─┬─> TASK-303
  TASK-203 ─> TASK-302 ─┘

Phase 4: Markdown 预览
  TASK-202 ─> TASK-401 ─┬─> TASK-403
  TASK-203 ─> TASK-402 ─┘

Phase 5: 登录与权限
  TASK-101 ─> TASK-501 ─> TASK-502 ─┬─> TASK-505
  TASK-102 ─> TASK-503 ─> TASK-504 ─┘
```

---

## 关键路径

```
TASK-101 → TASK-103 → TASK-201 → TASK-202 → TASK-203 → TASK-204
                                                    ↓
                                           (Phase 3-5 并行/可选)
```

**最短关键路径工时:** ~10h (不含可选阶段)

---

## 与原版对比

| 项目 | 原版 | 重构版 |
|------|------|--------|
| 开发顺序 | 后端全做 → 前端全做 → 部署 | 每个功能前后端并行 |
| 首次部署 | Phase 4 结束后 | Phase 2 结束后 |
| 问题定位 | 难 (整块排查) | 易 (精确到功能) |
| 迭代周期 | 长 | 短 |
| 总工时 | 42h | 21h |

---

## 完成定义 (DoD)

每个任务完成时必须满足：

- [ ] 功能实现完成
- [ ] 测试通过 (TDD)
- [ ] 代码已 commit (符合 Conventional Commits)
- [ ] 分支已合并到 develop
- [ ] 本 TASKS.md 已更新状态

---

_此文档为动态文档，随项目进展更新。_
