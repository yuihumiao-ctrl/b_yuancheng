import { RedisClientType } from 'redis';

export interface RoomState {
  videoTime: number;
  playbackRate: number;
  state: 'CREATED' | 'PLAYING' | 'PAUSED' | 'CLOSED';
  lastUpdate: number;
}

export class RoomManager {
  constructor(
    private redisClient: RedisClientType,
    private redisPub: RedisClientType,
    private redisSub: RedisClientType
  ) {}

  async getRoomState(roomId: string): Promise<RoomState | null> {
    const key = `room:${roomId}:state`;
    const data = await this.redisClient.hGetAll(key);

    if (!data || Object.keys(data).length === 0) {
      return null;
    }

    return {
      videoTime: parseFloat(data.videoTime || '0'),
      playbackRate: parseFloat(data.playbackRate || '1.0'),
      state: data.state as RoomState['state'],
      lastUpdate: parseInt(data.lastUpdate || '0')
    };
  }

  async updateRoomState(roomId: string, state: Partial<RoomState>): Promise<void> {
    const key = `room:${roomId}:state`;
    const updates: Record<string, string> = {};

    if (state.videoTime !== undefined) {
      updates.videoTime = state.videoTime.toString();
    }
    if (state.playbackRate !== undefined) {
      updates.playbackRate = state.playbackRate.toString();
    }
    if (state.state !== undefined) {
      updates.state = state.state;
    }
    updates.lastUpdate = Date.now().toString();

    await this.redisClient.hSet(key, updates);
  }

  async addMember(roomId: string, userId: string): Promise<void> {
    const key = `room:${roomId}:members`;
    await this.redisClient.sAdd(key, userId);
  }

  async removeMember(roomId: string, userId: string): Promise<void> {
    const key = `room:${roomId}:members`;
    await this.redisClient.sRem(key, userId);
  }

  async getMembers(roomId: string): Promise<string[]> {
    const key = `room:${roomId}:members`;
    return await this.redisClient.sMembers(key);
  }

  async getMemberCount(roomId: string): Promise<number> {
    const key = `room:${roomId}:members`;
    return await this.redisClient.sCard(key);
  }

  async setUserHeartbeat(userId: string, roomId: string): Promise<void> {
    const key = `user:${userId}:heartbeat`;
    await this.redisClient.setEx(key, 30, roomId);
  }

  async getUserRoom(userId: string): Promise<string | null> {
    const key = `user:${userId}:heartbeat`;
    return await this.redisClient.get(key);
  }

  async incrementSequence(roomId: string): Promise<number> {
    const key = `room:${roomId}:sequence`;
    return await this.redisClient.incr(key);
  }

  async publishToRoom(roomId: string, event: string, data: any): Promise<void> {
    const channel = `room:${roomId}:events`;
    await this.redisPub.publish(channel, JSON.stringify({ event, data }));
  }

  async subscribeToRoom(roomId: string, callback: (event: string, data: any) => void): Promise<void> {
    const channel = `room:${roomId}:events`;

    await this.redisSub.subscribe(channel, (message) => {
      try {
        const { event, data } = JSON.parse(message);
        callback(event, data);
      } catch (err) {
        console.error('Failed to parse room event:', err);
      }
    });
  }

  async unsubscribeFromRoom(roomId: string): Promise<void> {
    const channel = `room:${roomId}:events`;
    await this.redisSub.unsubscribe(channel);
  }
}
