import { Server, Socket } from 'socket.io';
import { createServer } from 'http';
import { createClient } from 'redis';
import * as dotenv from 'dotenv';
import { RoomManager } from './room-manager';
import { SyncProtocol } from './sync-protocol';
import { SocketHandlers } from './socket-handlers';

dotenv.config();

const PORT = process.env.PORT || 3000;
const REDIS_URL = process.env.REDIS_URL || 'redis://localhost:6379';

async function main() {
  // 创建HTTP服务器
  const httpServer = createServer();

  // 创建Socket.IO服务器
  const io = new Server(httpServer, {
    cors: {
      origin: '*',
      methods: ['GET', 'POST']
    },
    transports: ['websocket', 'polling']
  });

  // 连接Redis
  const redisClient = createClient({ url: REDIS_URL });
  const redisPub = redisClient.duplicate();
  const redisSub = redisClient.duplicate();

  await redisClient.connect();
  await redisPub.connect();
  await redisSub.connect();

  console.log('Redis connected');

  // 初始化管理器
  const roomManager = new RoomManager(redisClient, redisPub, redisSub);
  const syncProtocol = new SyncProtocol(redisClient, redisPub);
  const socketHandlers = new SocketHandlers(io, roomManager, syncProtocol);

  // 连接处理
  io.on('connection', (socket: Socket) => {
    console.log(`Client connected: ${socket.id}`);

    // 注册事件处理器
    socketHandlers.registerHandlers(socket);

    // 断开连接
    socket.on('disconnect', () => {
      console.log(`Client disconnected: ${socket.id}`);
      socketHandlers.handleDisconnect(socket);
    });
  });

  // 启动服务器
  httpServer.listen(PORT, () => {
    console.log(`WebSocket service running on port ${PORT}`);
  });

  // 优雅关闭
  process.on('SIGTERM', async () => {
    console.log('SIGTERM received, closing server...');
    io.close();
    await redisClient.quit();
    await redisPub.quit();
    await redisSub.quit();
    process.exit(0);
  });
}

main().catch((err) => {
  console.error('Failed to start server:', err);
  process.exit(1);
});
