import { Server, Socket } from 'socket.io';
import { RoomManager } from './room-manager';
import { SyncProtocol, SyncMessage } from './sync-protocol';

export class SocketHandlers {
  private userRooms: Map<string, string> = new Map();

  constructor(
    private io: Server,
    private roomManager: RoomManager,
    private syncProtocol: SyncProtocol
  ) {}

  registerHandlers(socket: Socket): void {
    // 加入房间
    socket.on('join_room', async (data: { roomId: string; userId: string }) => {
      await this.handleJoinRoom(socket, data);
    });

    // 离开房间
    socket.on('leave_room', async (data: { roomId: string; userId: string }) => {
      await this.handleLeaveRoom(socket, data);
    });

    // 同步事件
    socket.on('sync_event', async (data: SyncMessage) => {
      await this.handleSyncEvent(socket, data);
    });

    // 同步请求
    socket.on('sync_request', async (data: { roomId: string }) => {
      await this.handleSyncRequest(socket, data);
    });

    // 时钟同步
    socket.on('clock_sync', async (data: { clientSendTime: number }) => {
      await this.handleClockSync(socket, data);
    });

    // 聊天消息
    socket.on('chat_message', async (data: { roomId: string; userId: string; content: string }) => {
      await this.handleChatMessage(socket, data);
    });

    // 弹幕
    socket.on('danmaku', async (data: { roomId: string; userId: string; videoTime: number; content: string; color?: string }) => {
      await this.handleDanmaku(socket, data);
    });

    // 心跳
    socket.on('heartbeat', async (data: { userId: string; roomId: string }) => {
      await this.handleHeartbeat(socket, data);
    });
  }

  async handleJoinRoom(socket: Socket, data: { roomId: string; userId: string }): Promise<void> {
    try {
      const { roomId, userId } = data;

      // 加入Socket.IO房间
      await socket.join(roomId);

      // 添加到Redis
      await this.roomManager.addMember(roomId, userId);

      // 记录用户所在房间
      this.userRooms.set(socket.id, roomId);

      // 设置心跳
      await this.roomManager.setUserHeartbeat(userId, roomId);

      // 获取当前房间状态
      const roomState = await this.roomManager.getRoomState(roomId);
      const members = await this.roomManager.getMembers(roomId);

      // 通知用户加入成功
      socket.emit('join_room_success', {
        roomId,
        roomState,
        members
      });

      // 通知房间其他成员
      socket.to(roomId).emit('member_joined', {
        userId,
        memberCount: members.length
      });

      console.log(`User ${userId} joined room ${roomId}`);
    } catch (error) {
      console.error('Error joining room:', error);
      socket.emit('error', { message: 'Failed to join room' });
    }
  }

  async handleLeaveRoom(socket: Socket, data: { roomId: string; userId: string }): Promise<void> {
    try {
      const { roomId, userId } = data;

      // 离开Socket.IO房间
      await socket.leave(roomId);

      // 从Redis移除
      await this.roomManager.removeMember(roomId, userId);

      // 移除记录
      this.userRooms.delete(socket.id);

      // 通知房间其他成员
      const memberCount = await this.roomManager.getMemberCount(roomId);
      socket.to(roomId).emit('member_left', {
        userId,
        memberCount
      });

      console.log(`User ${userId} left room ${roomId}`);
    } catch (error) {
      console.error('Error leaving room:', error);
      socket.emit('error', { message: 'Failed to leave room' });
    }
  }

  async handleSyncEvent(socket: Socket, data: SyncMessage): Promise<void> {
    try {
      // 处理同步事件
      const syncEvent = await this.syncProtocol.handleSyncEvent(this.roomManager, data);

      // 广播给房间所有成员
      this.io.to(data.roomId).emit('sync_event', syncEvent);

      console.log(`Sync event in room ${data.roomId}: ${data.action} at ${data.videoTime}s`);
    } catch (error) {
      console.error('Error handling sync event:', error);
      socket.emit('error', { message: 'Failed to sync' });
    }
  }

  async handleSyncRequest(socket: Socket, data: { roomId: string }): Promise<void> {
    try {
      const response = await this.syncProtocol.handleSyncRequest(this.roomManager, data.roomId);
      socket.emit('sync_response', response);
    } catch (error) {
      console.error('Error handling sync request:', error);
      socket.emit('error', { message: 'Failed to get room state' });
    }
  }

  async handleClockSync(socket: Socket, data: { clientSendTime: number }): Promise<void> {
    try {
      const response = await this.syncProtocol.handleClockSync(data.clientSendTime);
      socket.emit('clock_sync_response', response);
    } catch (error) {
      console.error('Error handling clock sync:', error);
    }
  }

  async handleChatMessage(socket: Socket, data: { roomId: string; userId: string; content: string }): Promise<void> {
    try {
      const { roomId, userId, content } = data;

      const message = {
        id: `msg_${Date.now()}_${Math.random().toString(36).substr(2, 9)}`,
        userId,
        content,
        timestamp: Date.now()
      };

      // 广播给房间所有成员
      this.io.to(roomId).emit('chat_message', message);

      console.log(`Chat message in room ${roomId} from ${userId}`);
    } catch (error) {
      console.error('Error handling chat message:', error);
      socket.emit('error', { message: 'Failed to send message' });
    }
  }

  async handleDanmaku(socket: Socket, data: { roomId: string; userId: string; videoTime: number; content: string; color?: string }): Promise<void> {
    try {
      const { roomId, userId, videoTime, content, color } = data;

      const danmaku = {
        id: `dm_${Date.now()}_${Math.random().toString(36).substr(2, 9)}`,
        userId,
        videoTime,
        content,
        color: color || '#FFFFFF',
        timestamp: Date.now()
      };

      // 广播给房间所有成员
      this.io.to(roomId).emit('danmaku', danmaku);

      console.log(`Danmaku in room ${roomId} at ${videoTime}s`);
    } catch (error) {
      console.error('Error handling danmaku:', error);
      socket.emit('error', { message: 'Failed to send danmaku' });
    }
  }

  async handleHeartbeat(socket: Socket, data: { userId: string; roomId: string }): Promise<void> {
    try {
      await this.roomManager.setUserHeartbeat(data.userId, data.roomId);
    } catch (error) {
      console.error('Error handling heartbeat:', error);
    }
  }

  async handleDisconnect(socket: Socket): Promise<void> {
    const roomId = this.userRooms.get(socket.id);
    if (roomId) {
      // 这里可以添加清理逻辑
      this.userRooms.delete(socket.id);
    }
  }
}
