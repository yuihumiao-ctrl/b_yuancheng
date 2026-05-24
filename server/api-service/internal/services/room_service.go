package services

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"bilibili-watch-party/api-service/internal/models"
	"bilibili-watch-party/api-service/internal/repository"

	"github.com/go-redis/redis/v8"
	"github.com/google/uuid"
)

type RoomService struct {
	roomRepo    *repository.RoomRepository
	userRepo    *repository.UserRepository
	redisClient *redis.Client
}

func NewRoomService(roomRepo *repository.RoomRepository, userRepo *repository.UserRepository, redisClient *redis.Client) *RoomService {
	return &RoomService{
		roomRepo:    roomRepo,
		userRepo:    userRepo,
		redisClient: redisClient,
	}
}

func (s *RoomService) CreateRoom(ctx context.Context, hostID uuid.UUID, req *models.CreateRoomRequest) (*models.Room, error) {
	// 生成唯一房间码
	roomCode, err := s.generateRoomCode()
	if err != nil {
		return nil, fmt.Errorf("failed to generate room code: %w", err)
	}

	// 设置默认值
	controlMode := req.ControlMode
	if controlMode == "" {
		controlMode = "OWNER_ONLY"
	}

	room := &models.Room{
		ID:          uuid.New(),
		RoomCode:    roomCode,
		RoomName:    req.RoomName,
		HostID:      hostID,
		VideoID:     req.VideoID,
		ControlMode: controlMode,
		MaxMembers:  50,
		IsPublic:    req.IsPublic,
		State:       "CREATED",
	}

	// 如果有密码，进行哈希处理（简化版，生产环境应使用bcrypt）
	if req.Password != "" {
		room.PasswordHash = &req.Password
	}

	// 创建房间
	if err := s.roomRepo.Create(ctx, room); err != nil {
		return nil, fmt.Errorf("failed to create room: %w", err)
	}

	// 房主自动加入房间
	member := &models.RoomMember{
		RoomID:   room.ID,
		UserID:   hostID,
		Role:     "HOST",
		JoinedAt: time.Now(),
	}

	if err := s.roomRepo.AddMember(ctx, member); err != nil {
		return nil, fmt.Errorf("failed to add host to room: %w", err)
	}

	// 初始化Redis房间状态
	if err := s.initRoomState(ctx, room.ID); err != nil {
		return nil, fmt.Errorf("failed to initialize room state: %w", err)
	}

	return room, nil
}

func (s *RoomService) GetRoom(ctx context.Context, roomCode string) (*models.Room, error) {
	return s.roomRepo.GetByCode(ctx, roomCode)
}

func (s *RoomService) JoinRoom(ctx context.Context, userID uuid.UUID, roomCode string, password string) error {
	// 获取房间信息
	room, err := s.roomRepo.GetByCode(ctx, roomCode)
	if err != nil {
		return fmt.Errorf("room not found: %w", err)
	}

	// 检查房间状态
	if room.State == "CLOSED" {
		return fmt.Errorf("room is closed")
	}

	// 检查密码
	if room.PasswordHash != nil && *room.PasswordHash != password {
		return fmt.Errorf("invalid password")
	}

	// 检查房间人数
	count, err := s.roomRepo.GetMemberCount(ctx, room.ID)
	if err != nil {
		return fmt.Errorf("failed to get member count: %w", err)
	}

	if count >= room.MaxMembers {
		return fmt.Errorf("room is full")
	}

	// 添加成员
	member := &models.RoomMember{
		RoomID:   room.ID,
		UserID:   userID,
		Role:     "MEMBER",
		JoinedAt: time.Now(),
	}

	if err := s.roomRepo.AddMember(ctx, member); err != nil {
		return fmt.Errorf("failed to join room: %w", err)
	}

	// 更新Redis成员列表
	if err := s.addMemberToRedis(ctx, room.ID, userID); err != nil {
		return fmt.Errorf("failed to update redis: %w", err)
	}

	return nil
}

func (s *RoomService) LeaveRoom(ctx context.Context, userID uuid.UUID, roomCode string) error {
	room, err := s.roomRepo.GetByCode(ctx, roomCode)
	if err != nil {
		return fmt.Errorf("room not found: %w", err)
	}

	if err := s.roomRepo.RemoveMember(ctx, room.ID, userID); err != nil {
		return fmt.Errorf("failed to leave room: %w", err)
	}

	// 从Redis移除成员
	if err := s.removeMemberFromRedis(ctx, room.ID, userID); err != nil {
		return fmt.Errorf("failed to update redis: %w", err)
	}

	return nil
}

func (s *RoomService) GetRoomMembers(ctx context.Context, roomCode string) ([]models.RoomMember, error) {
	room, err := s.roomRepo.GetByCode(ctx, roomCode)
	if err != nil {
		return nil, fmt.Errorf("room not found: %w", err)
	}

	return s.roomRepo.GetMembers(ctx, room.ID)
}

func (s *RoomService) UpdateRoom(ctx context.Context, roomCode string, hostID uuid.UUID, updates map[string]interface{}) error {
	room, err := s.roomRepo.GetByCode(ctx, roomCode)
	if err != nil {
		return fmt.Errorf("room not found: %w", err)
	}

	// 验证是否为房主
	if room.HostID != hostID {
		return fmt.Errorf("only host can update room")
	}

	// 更新字段
	if name, ok := updates["room_name"].(string); ok {
		room.RoomName = name
	}
	if mode, ok := updates["control_mode"].(string); ok {
		room.ControlMode = mode
	}
	if isPublic, ok := updates["is_public"].(bool); ok {
		room.IsPublic = isPublic
	}

	return s.roomRepo.Update(ctx, room)
}

func (s *RoomService) CloseRoom(ctx context.Context, roomCode string, hostID uuid.UUID) error {
	room, err := s.roomRepo.GetByCode(ctx, roomCode)
	if err != nil {
		return fmt.Errorf("room not found: %w", err)
	}

	// 验证是否为房主
	if room.HostID != hostID {
		return fmt.Errorf("only host can close room")
	}

	if err := s.roomRepo.Close(ctx, room.ID); err != nil {
		return fmt.Errorf("failed to close room: %w", err)
	}

	// 清理Redis数据
	if err := s.cleanupRoomState(ctx, room.ID); err != nil {
		return fmt.Errorf("failed to cleanup redis: %w", err)
	}

	return nil
}

// Redis操作

func (s *RoomService) initRoomState(ctx context.Context, roomID uuid.UUID) error {
	key := fmt.Sprintf("room:%s:state", roomID.String())
	return s.redisClient.HSet(ctx, key,
		"videoTime", 0,
		"playbackRate", 1.0,
		"state", "CREATED",
		"lastUpdate", time.Now().Unix(),
	).Err()
}

func (s *RoomService) addMemberToRedis(ctx context.Context, roomID, userID uuid.UUID) error {
	key := fmt.Sprintf("room:%s:members", roomID.String())
	return s.redisClient.SAdd(ctx, key, userID.String()).Err()
}

func (s *RoomService) removeMemberFromRedis(ctx context.Context, roomID, userID uuid.UUID) error {
	key := fmt.Sprintf("room:%s:members", roomID.String())
	return s.redisClient.SRem(ctx, key, userID.String()).Err()
}

func (s *RoomService) cleanupRoomState(ctx context.Context, roomID uuid.UUID) error {
	stateKey := fmt.Sprintf("room:%s:state", roomID.String())
	membersKey := fmt.Sprintf("room:%s:members", roomID.String())
	seqKey := fmt.Sprintf("room:%s:sequence", roomID.String())

	pipe := s.redisClient.Pipeline()
	pipe.Del(ctx, stateKey)
	pipe.Del(ctx, membersKey)
	pipe.Del(ctx, seqKey)
	_, err := pipe.Exec(ctx)
	return err
}

// 生成6位随机房间码
func (s *RoomService) generateRoomCode() (string, error) {
	const charset = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	const codeLength = 6

	for i := 0; i < 10; i++ {
		bytes := make([]byte, codeLength)
		if _, err := rand.Read(bytes); err != nil {
			return "", err
		}

		code := make([]byte, codeLength)
		for i, b := range bytes {
			code[i] = charset[int(b)%len(charset)]
		}

		roomCode := string(code)

		// 检查是否已存在
		_, err := s.roomRepo.GetByCode(context.Background(), roomCode)
		if err != nil {
			return roomCode, nil
		}
	}

	return "", fmt.Errorf("failed to generate unique room code")
}

func generateRandomString(length int) string {
	bytes := make([]byte, length)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)[:length]
}
