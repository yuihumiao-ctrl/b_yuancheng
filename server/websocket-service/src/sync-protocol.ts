import { RedisClientType } from 'redis';
import { RoomManager } from './room-manager';

export type SyncAction = 'PLAY' | 'PAUSE' | 'SEEK' | 'SPEED_CHANGE';

export interface SyncMessage {
  roomId: string;
  userId: string;
  action: SyncAction;
  videoTime: number;
  playbackRate: number;
  clientTimestamp: number;
}

export interface SyncEvent extends SyncMessage {
  serverTimestamp: number;
  sequence: number;
}

export class SyncProtocol {
  constructor(
    private redisClient: RedisClientType,
    private redisPub: RedisClientType
  ) {}

  async handleSyncEvent(
    roomManager: RoomManager,
    message: SyncMessage
  ): Promise<SyncEvent> {
    // 更新房间状态
    await roomManager.updateRoomState(message.roomId, {
      videoTime: message.videoTime,
      playbackRate: message.playbackRate,
      state: message.action === 'PLAY' ? 'PLAYING' : 'PAUSED'
    });

    // 生成序列号
    const sequence = await roomManager.incrementSequence(message.roomId);

    // 构建同步事件
    const syncEvent: SyncEvent = {
      ...message,
      serverTimestamp: Date.now(),
      sequence
    };

    return syncEvent;
  }

  async handleSyncRequest(roomManager: RoomManager, roomId: string): Promise<any> {
    const state = await roomManager.getRoomState(roomId);

    if (!state) {
      throw new Error('Room not found');
    }

    return {
      videoTime: state.videoTime,
      playbackRate: state.playbackRate,
      state: state.state,
      serverTimestamp: Date.now()
    };
  }

  async handleClockSync(clientSendTime: number): Promise<any> {
    const serverReceiveTime = Date.now();
    const serverSendTime = Date.now();

    return {
      clientSendTime,
      serverReceiveTime,
      serverSendTime
    };
  }
}
