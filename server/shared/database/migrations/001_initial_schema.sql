-- B站多人同步观看应用 - 数据库初始化脚本

-- 用户表
CREATE TABLE users (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  username VARCHAR(100) NOT NULL,
  avatar_url VARCHAR(500),
  bilibili_uid VARCHAR(64),
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_users_bilibili_uid ON users(bilibili_uid);

-- 房间表
CREATE TABLE rooms (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  room_code VARCHAR(20) UNIQUE NOT NULL,
  room_name VARCHAR(200) NOT NULL,
  host_id UUID NOT NULL REFERENCES users(id),
  video_id VARCHAR(100) NOT NULL,
  video_title VARCHAR(500),
  video_duration INTEGER,
  control_mode VARCHAR(20) DEFAULT 'OWNER_ONLY',
  max_members INTEGER DEFAULT 50,
  is_public BOOLEAN DEFAULT true,
  password_hash VARCHAR(128),
  state VARCHAR(20) DEFAULT 'CREATED',
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  closed_at TIMESTAMP
);

CREATE INDEX idx_rooms_room_code ON rooms(room_code);
CREATE INDEX idx_rooms_state ON rooms(state);
CREATE INDEX idx_rooms_host_id ON rooms(host_id);
CREATE INDEX idx_rooms_created_at ON rooms(created_at);

-- 房间成员表
CREATE TABLE room_members (
  room_id UUID NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
  user_id UUID NOT NULL REFERENCES users(id),
  role VARCHAR(20) DEFAULT 'MEMBER',
  joined_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  left_at TIMESTAMP,
  PRIMARY KEY (room_id, user_id)
);

CREATE INDEX idx_room_members_user_id ON room_members(user_id);
CREATE INDEX idx_room_members_joined_at ON room_members(joined_at);

-- 播放历史表
CREATE TABLE playback_history (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  room_id UUID NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
  user_id UUID NOT NULL REFERENCES users(id),
  video_id VARCHAR(100) NOT NULL,
  action VARCHAR(20) NOT NULL,
  video_time DECIMAL(10, 3),
  playback_rate DECIMAL(3, 2),
  timestamp TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_playback_history_room_id ON playback_history(room_id);
CREATE INDEX idx_playback_history_user_video ON playback_history(user_id, video_id);
CREATE INDEX idx_playback_history_timestamp ON playback_history(timestamp);

-- 聊天消息表
CREATE TABLE chat_messages (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  message_id VARCHAR(64) UNIQUE NOT NULL,
  room_id UUID NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
  user_id UUID NOT NULL REFERENCES users(id),
  content TEXT NOT NULL,
  message_type VARCHAR(20) DEFAULT 'TEXT',
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_chat_messages_room_created ON chat_messages(room_id, created_at);
CREATE INDEX idx_chat_messages_message_id ON chat_messages(message_id);

-- 弹幕表
CREATE TABLE danmaku (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  danmaku_id VARCHAR(64) UNIQUE NOT NULL,
  room_id UUID NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
  user_id UUID NOT NULL REFERENCES users(id),
  video_time DECIMAL(10, 3) NOT NULL,
  content VARCHAR(500) NOT NULL,
  color VARCHAR(20) DEFAULT '#FFFFFF',
  font_size INTEGER DEFAULT 25,
  position VARCHAR(20) DEFAULT 'SCROLL',
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_danmaku_room_video_time ON danmaku(room_id, video_time);
CREATE INDEX idx_danmaku_danmaku_id ON danmaku(danmaku_id);

-- 房间邀请表
CREATE TABLE room_invitations (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  invitation_code VARCHAR(64) UNIQUE NOT NULL,
  room_id UUID NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
  created_by UUID NOT NULL REFERENCES users(id),
  expires_at TIMESTAMP NOT NULL,
  max_uses INTEGER DEFAULT 1,
  used_count INTEGER DEFAULT 0,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_room_invitations_code ON room_invitations(invitation_code);
CREATE INDEX idx_room_invitations_room_id ON room_invitations(room_id);
CREATE INDEX idx_room_invitations_expires_at ON room_invitations(expires_at);

-- 创建更新时间触发器函数
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

-- 为用户表添加更新时间触发器
CREATE TRIGGER update_users_updated_at BEFORE UPDATE ON users
FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- 插入测试数据（可选）
-- INSERT INTO users (username, avatar_url) VALUES
-- ('测试用户1', 'https://example.com/avatar1.jpg'),
-- ('测试用户2', 'https://example.com/avatar2.jpg');
