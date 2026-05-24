# B站多人同步观看应用 (Bilibili Watch Party)

一个支持多人远程同步观看B站视频的移动应用，类似Netflix Party。

## 项目概述

### 核心功能
- ✅ 实时播放同步（播放/暂停/进度跳转）
- ✅ 房间管理（创建/加入房间、权限控制）
- ✅ 实时聊天和弹幕
- ✅ 观看历史同步
- ✅ B站视频流解析

### 技术栈

**前端（移动端）**
- Flutter - 跨平台移动开发框架
- Riverpod - 状态管理
- socket_io_client - WebSocket实时通信
- media_kit - 视频播放

**后端**
- Go + Gin - API服务（房间管理、业务逻辑）
- Node.js + Socket.IO - WebSocket服务（实时通信）
- PostgreSQL - 主数据库
- Redis - 缓存和消息队列
- Nginx - API网关和负载均衡

## 项目结构

```
bilibili-watch-party/
├── server/
│   ├── api-service/          # Go API服务
│   │   ├── cmd/
│   │   │   └── main.go       # 主入口
│   │   ├── internal/
│   │   │   ├── handlers/     # HTTP处理器
│   │   │   ├── models/       # 数据模型
│   │   │   ├── services/     # 业务逻辑
│   │   │   └── repository/   # 数据访问层
│   │   ├── go.mod
│   │   └── Dockerfile
│   │
│   ├── websocket-service/    # Node.js WebSocket服务
│   │   ├── src/
│   │   │   ├── index.ts
│   │   │   ├── room-manager.ts
│   │   │   ├── sync-protocol.ts
│   │   │   └── socket-handlers.ts
│   │   ├── package.json
│   │   └── Dockerfile
│   │
│   └── shared/               # 共享配置
│       ├── database/
│       │   └── migrations/
│       │       └── 001_initial_schema.sql
│       ├── docker-compose.yml
│       └── nginx.conf
│
├── mobile/                   # Flutter移动端
│   ├── lib/
│   │   ├── main.dart
│   │   ├── models/
│   │   ├── services/
│   │   ├── providers/
│   │   ├── screens/
│   │   └── widgets/
│   └── pubspec.yaml
│
└── docs/                     # 文档
    ├── api.md
    ├── sync-protocol.md
    └── architecture.md
```

## 快速开始

### 前置要求

- Docker & Docker Compose
- Go 1.21+
- Node.js 18+
- Flutter 3.0+

### 1. 启动后端服务

```bash
cd server/shared
docker-compose up -d
```

这将启动以下服务：
- PostgreSQL (端口 5432)
- Redis (端口 6379)
- API服务 (端口 8080)
- WebSocket服务 (端口 3000)
- Nginx (端口 80)

### 2. 验证服务状态

```bash
# 检查所有容器是否运行
docker-compose ps

# 测试API健康检查
curl http://localhost/health

# 测试API服务
curl http://localhost/api/v1/health
```

### 3. 查看日志

```bash
# 查看所有服务日志
docker-compose logs -f

# 查看特定服务日志
docker-compose logs -f api-service
docker-compose logs -f websocket-service
```

### 4. 开发模式（本地运行）

**运行Go API服务：**
```bash
cd server/api-service
go mod download
go run cmd/main.go
```

**运行Node.js WebSocket服务：**
```bash
cd server/websocket-service
npm install
npm run dev
```

### 5. 初始化Flutter项目

```bash
cd mobile
flutter pub get
flutter run
```

## API文档

### 房间管理

**创建房间**
```http
POST /api/v1/rooms
Content-Type: application/json

{
  "room_name": "一起看番",
  "video_id": "BV1xx411c7mD",
  "control_mode": "OWNER_ONLY",
  "is_public": true
}

Response:
{
  "id": "uuid",
  "room_code": "ABC123",
  "room_name": "一起看番",
  "host_id": "uuid",
  "video_id": "BV1xx411c7mD",
  "state": "CREATED",
  "created_at": "2024-01-01T00:00:00Z"
}
```

**加入房间**
```http
POST /api/v1/rooms/:roomCode/join
Content-Type: application/json

{
  "room_code": "ABC123",
  "password": ""
}
```

**获取房间信息**
```http
GET /api/v1/rooms/:roomCode
```

**获取房间成员**
```http
GET /api/v1/rooms/:roomCode/members
```

### B站视频

**获取视频信息**
```http
GET /api/v1/bilibili/video/:bvid
```

**获取播放地址**
```http
GET /api/v1/bilibili/playurl/:bvid?cid=xxx&quality=80
```

## WebSocket协议

### 连接

```javascript
const socket = io('http://localhost:3000', {
  auth: {
    token: 'jwt_token'
  }
});
```

### 消息类型

**加入房间**
```javascript
socket.emit('join_room', {
  roomId: 'room_uuid',
  userId: 'user_uuid'
});
```

**播放控制**
```javascript
socket.emit('sync_event', {
  roomId: 'room_uuid',
  action: 'PLAY', // PLAY, PAUSE, SEEK
  videoTime: 125.340,
  playbackRate: 1.0,
  clientTimestamp: Date.now()
});
```

**接收同步事件**
```javascript
socket.on('sync_event', (data) => {
  console.log('Sync event:', data);
  // {
  //   action: 'PLAY',
  //   videoTime: 125.340,
  //   playbackRate: 1.0,
  //   serverTimestamp: 1234567890,
  //   sequence: 123
  // }
});
```

**发送聊天消息**
```javascript
socket.emit('chat_message', {
  roomId: 'room_uuid',
  content: 'Hello!'
});
```

## 数据库Schema

主要表结构：

- `users` - 用户信息
- `rooms` - 房间信息
- `room_members` - 房间成员关系
- `playback_history` - 播放历史
- `chat_messages` - 聊天消息
- `danmaku` - 弹幕
- `room_invitations` - 房间邀请

详细schema见 `server/shared/database/migrations/001_initial_schema.sql`

## Redis数据结构

```
# 房间状态
room:{roomId}:state -> Hash {videoTime, playbackRate, state, lastUpdate}

# 房间成员
room:{roomId}:members -> Set {userId1, userId2, ...}

# 用户心跳
user:{userId}:heartbeat -> String (roomId) with 30s TTL

# 消息序列号
room:{roomId}:sequence -> Integer
```

## 开发进度

### ✅ 已完成
- [x] 项目结构搭建
- [x] 数据库设计和迁移脚本
- [x] Docker Compose配置
- [x] Go API服务基础框架
- [x] 数据模型定义
- [x] 房间管理仓储层
- [x] 用户管理仓储层
- [x] 房间管理服务层

### 🚧 进行中
- [ ] B站视频解析服务
- [ ] HTTP处理器实现
- [ ] Node.js WebSocket服务
- [ ] 实时同步协议实现
- [ ] Flutter移动端开发

### 📋 待开发
- [ ] 聊天和弹幕系统
- [ ] 时钟同步机制
- [ ] 用户认证系统
- [ ] 观看历史功能
- [ ] 性能优化
- [ ] 单元测试
- [ ] 集成测试

## 环境变量

**API服务 (.env)**
```env
DATABASE_URL=postgres://admin:password@localhost:5432/watchparty?sslmode=disable
REDIS_URL=redis://localhost:6379
PORT=8080
GIN_MODE=debug
```

**WebSocket服务 (.env)**
```env
REDIS_URL=redis://localhost:6379
PORT=3000
NODE_ENV=development
```

## 故障排查

### 数据库连接失败
```bash
# 检查PostgreSQL是否运行
docker-compose ps postgres

# 查看PostgreSQL日志
docker-compose logs postgres

# 手动连接测试
psql -h localhost -U admin -d watchparty
```

### Redis连接失败
```bash
# 检查Redis是否运行
docker-compose ps redis

# 测试Redis连接
redis-cli ping
```

### 端口冲突
如果端口被占用，修改 `docker-compose.yml` 中的端口映射。

## 贡献指南

1. Fork项目
2. 创建特性分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 开启Pull Request

## 许可证

本项目仅供学习研究使用，请遵守B站服务条款。

## 免责声明

- 本项目不存储任何视频内容
- 仅用于个人学习和研究目的
- 请勿用于商业用途
- 使用本项目产生的任何法律责任由使用者自行承担

## 联系方式

如有问题或建议，请提交Issue。
