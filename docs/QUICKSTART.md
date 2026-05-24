# 快速启动指南

## 项目已完成的部分

### ✅ 后端服务（已完成）
- 数据库设计和迁移脚本
- Go API服务（房间管理、B站视频解析）
- Node.js WebSocket服务（实时同步、聊天）
- Docker容器化配置
- Redis缓存和消息队列

### 🚧 待开发部分
- Flutter移动端应用
- 用户认证系统
- 完整的测试套件

## 启动后端服务

### 方式1：使用Docker Compose（推荐）

```bash
# 进入共享配置目录
cd server/shared

# 启动所有服务
docker-compose up -d

# 查看服务状态
docker-compose ps

# 查看日志
docker-compose logs -f
```

服务启动后：
- PostgreSQL: `localhost:5432`
- Redis: `localhost:6379`
- API服务: `localhost:8080`
- WebSocket服务: `localhost:3000`
- Nginx: `localhost:80`

### 方式2：本地开发模式

**1. 启动PostgreSQL和Redis**
```bash
cd server/shared
docker-compose up -d postgres redis
```

**2. 运行Go API服务**
```bash
cd server/api-service

# 安装依赖
go mod download

# 运行服务
go run cmd/main.go
```

**3. 运行Node.js WebSocket服务**
```bash
cd server/websocket-service

# 安装依赖
npm install

# 开发模式运行
npm run dev
```

## 测试API

### 创建房间
```bash
curl -X POST http://localhost:8080/api/v1/rooms \
  -H "Content-Type: application/json" \
  -d '{
    "room_name": "一起看番",
    "video_id": "BV1xx411c7mD",
    "control_mode": "OWNER_ONLY",
    "is_public": true
  }'
```

响应示例：
```json
{
  "id": "uuid",
  "room_code": "ABC123",
  "room_name": "一起看番",
  "video_id": "BV1xx411c7mD",
  "state": "CREATED",
  "created_at": "2024-01-01T00:00:00Z"
}
```

### 获取房间信息
```bash
curl http://localhost:8080/api/v1/rooms/ABC123
```

### 获取B站视频信息
```bash
curl http://localhost:8080/api/v1/bilibili/video/BV1xx411c7mD
```

## 测试WebSocket

使用浏览器控制台或Node.js测试：

```javascript
// 连接WebSocket
const socket = io('http://localhost:3000');

// 加入房间
socket.emit('join_room', {
  roomId: 'room_uuid',
  userId: 'user_uuid'
});

// 监听加入成功
socket.on('join_room_success', (data) => {
  console.log('Joined room:', data);
});

// 发送播放同步事件
socket.emit('sync_event', {
  roomId: 'room_uuid',
  userId: 'user_uuid',
  action: 'PLAY',
  videoTime: 10.5,
  playbackRate: 1.0,
  clientTimestamp: Date.now()
});

// 监听同步事件
socket.on('sync_event', (data) => {
  console.log('Sync event:', data);
});

// 发送聊天消息
socket.emit('chat_message', {
  roomId: 'room_uuid',
  userId: 'user_uuid',
  content: 'Hello!'
});

// 监听聊天消息
socket.on('chat_message', (data) => {
  console.log('Chat:', data);
});
```

## 数据库管理

### 连接数据库
```bash
# 使用psql连接
docker exec -it watchparty-postgres psql -U admin -d watchparty

# 或使用任何PostgreSQL客户端
# Host: localhost
# Port: 5432
# Database: watchparty
# User: admin
# Password: password
```

### 查看表
```sql
-- 查看所有表
\dt

-- 查看房间
SELECT * FROM rooms;

-- 查看房间成员
SELECT * FROM room_members;
```

### 重置数据库
```bash
cd server/shared
docker-compose down -v
docker-compose up -d
```

## Redis管理

### 连接Redis
```bash
# 使用redis-cli
docker exec -it watchparty-redis redis-cli

# 查看所有键
KEYS *

# 查看房间状态
HGETALL room:{roomId}:state

# 查看房间成员
SMEMBERS room:{roomId}:members
```

## 常见问题

### 端口冲突
如果端口被占用，修改 `docker-compose.yml` 中的端口映射：
```yaml
ports:
  - "5433:5432"  # 将PostgreSQL改为5433
```

### Go依赖下载失败
```bash
# 设置Go代理
go env -w GOPROXY=https://goproxy.cn,direct
```

### Node.js依赖安装失败
```bash
# 使用国内镜像
npm config set registry https://registry.npmmirror.com
```

### 数据库连接失败
检查环境变量：
```bash
# 查看API服务日志
docker-compose logs api-service

# 确认PostgreSQL已启动
docker-compose ps postgres
```

## 下一步

### 开发Flutter移动端
1. 安装Flutter SDK
2. 创建新项目：`flutter create mobile`
3. 添加依赖：socket_io_client, video_player, riverpod
4. 实现UI和业务逻辑

### 添加用户认证
1. 实现JWT token生成和验证
2. 添加用户注册/登录API
3. WebSocket连接时验证token
4. 保护需要认证的API端点

### 部署到生产环境
1. 配置HTTPS/WSS
2. 设置环境变量
3. 配置反向代理
4. 设置日志收集
5. 配置监控和告警

## 项目结构总结

```
✅ server/api-service/          Go API服务
  ✅ cmd/main.go               主入口
  ✅ internal/models/          数据模型
  ✅ internal/repository/      数据访问层
  ✅ internal/services/        业务逻辑
  ✅ internal/handlers/        HTTP处理器
  ✅ Dockerfile               容器配置

✅ server/websocket-service/   Node.js WebSocket服务
  ✅ src/index.ts             主入口
  ✅ src/room-manager.ts      房间管理
  ✅ src/sync-protocol.ts     同步协议
  ✅ src/socket-handlers.ts   事件处理
  ✅ Dockerfile               容器配置

✅ server/shared/              共享配置
  ✅ database/migrations/     数据库迁移
  ✅ docker-compose.yml       容器编排
  ✅ nginx.conf               反向代理配置

🚧 mobile/                     Flutter移动端（待开发）
```

## 技术支持

如遇到问题，请检查：
1. Docker服务是否正常运行
2. 端口是否被占用
3. 环境变量是否正确配置
4. 日志中的错误信息

查看详细文档：[README.md](../README.md)
