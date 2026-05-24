package models

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID          uuid.UUID  `json:"id" db:"id"`
	Username    string     `json:"username" db:"username"`
	AvatarURL   *string    `json:"avatar_url,omitempty" db:"avatar_url"`
	BilibiliUID *string    `json:"bilibili_uid,omitempty" db:"bilibili_uid"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at" db:"updated_at"`
}

type Room struct {
	ID            uuid.UUID  `json:"id" db:"id"`
	RoomCode      string     `json:"room_code" db:"room_code"`
	RoomName      string     `json:"room_name" db:"room_name"`
	HostID        uuid.UUID  `json:"host_id" db:"host_id"`
	VideoID       string     `json:"video_id" db:"video_id"`
	VideoTitle    *string    `json:"video_title,omitempty" db:"video_title"`
	VideoDuration *int       `json:"video_duration,omitempty" db:"video_duration"`
	ControlMode   string     `json:"control_mode" db:"control_mode"`
	MaxMembers    int        `json:"max_members" db:"max_members"`
	IsPublic      bool       `json:"is_public" db:"is_public"`
	PasswordHash  *string    `json:"-" db:"password_hash"`
	State         string     `json:"state" db:"state"`
	CreatedAt     time.Time  `json:"created_at" db:"created_at"`
	ClosedAt      *time.Time `json:"closed_at,omitempty" db:"closed_at"`
}

type RoomMember struct {
	RoomID   uuid.UUID  `json:"room_id" db:"room_id"`
	UserID   uuid.UUID  `json:"user_id" db:"user_id"`
	Role     string     `json:"role" db:"role"`
	JoinedAt time.Time  `json:"joined_at" db:"joined_at"`
	LeftAt   *time.Time `json:"left_at,omitempty" db:"left_at"`
}

type PlaybackHistory struct {
	ID           uuid.UUID `json:"id" db:"id"`
	RoomID       uuid.UUID `json:"room_id" db:"room_id"`
	UserID       uuid.UUID `json:"user_id" db:"user_id"`
	VideoID      string    `json:"video_id" db:"video_id"`
	Action       string    `json:"action" db:"action"`
	VideoTime    *float64  `json:"video_time,omitempty" db:"video_time"`
	PlaybackRate *float64  `json:"playback_rate,omitempty" db:"playback_rate"`
	Timestamp    time.Time `json:"timestamp" db:"timestamp"`
}

type ChatMessage struct {
	ID          uuid.UUID `json:"id" db:"id"`
	MessageID   string    `json:"message_id" db:"message_id"`
	RoomID      uuid.UUID `json:"room_id" db:"room_id"`
	UserID      uuid.UUID `json:"user_id" db:"user_id"`
	Content     string    `json:"content" db:"content"`
	MessageType string    `json:"message_type" db:"message_type"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

type Danmaku struct {
	ID        uuid.UUID `json:"id" db:"id"`
	DanmakuID string    `json:"danmaku_id" db:"danmaku_id"`
	RoomID    uuid.UUID `json:"room_id" db:"room_id"`
	UserID    uuid.UUID `json:"user_id" db:"user_id"`
	VideoTime float64   `json:"video_time" db:"video_time"`
	Content   string    `json:"content" db:"content"`
	Color     string    `json:"color" db:"color"`
	FontSize  int       `json:"font_size" db:"font_size"`
	Position  string    `json:"position" db:"position"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

type RoomInvitation struct {
	ID             uuid.UUID `json:"id" db:"id"`
	InvitationCode string    `json:"invitation_code" db:"invitation_code"`
	RoomID         uuid.UUID `json:"room_id" db:"room_id"`
	CreatedBy      uuid.UUID `json:"created_by" db:"created_by"`
	ExpiresAt      time.Time `json:"expires_at" db:"expires_at"`
	MaxUses        int       `json:"max_uses" db:"max_uses"`
	UsedCount      int       `json:"used_count" db:"used_count"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
}

// DTO (Data Transfer Objects)

type CreateRoomRequest struct {
	RoomName    string `json:"room_name" binding:"required"`
	VideoID     string `json:"video_id" binding:"required"`
	ControlMode string `json:"control_mode"`
	IsPublic    bool   `json:"is_public"`
	Password    string `json:"password,omitempty"`
}

type JoinRoomRequest struct {
	RoomCode string `json:"room_code" binding:"required"`
	Password string `json:"password,omitempty"`
}

type RoomStateResponse struct {
	Room    Room         `json:"room"`
	Members []RoomMember `json:"members"`
}
