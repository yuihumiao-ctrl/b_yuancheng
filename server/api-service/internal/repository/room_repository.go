package repository

import (
	"context"
	"database/sql"
	"fmt"

	"bilibili-watch-party/api-service/internal/models"

	"github.com/google/uuid"
)

type RoomRepository struct {
	db *sql.DB
}

func NewRoomRepository(db *sql.DB) *RoomRepository {
	return &RoomRepository{db: db}
}

func (r *RoomRepository) Create(ctx context.Context, room *models.Room) error {
	query := `
		INSERT INTO rooms (id, room_code, room_name, host_id, video_id, video_title,
			video_duration, control_mode, max_members, is_public, password_hash, state)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		RETURNING created_at
	`

	return r.db.QueryRowContext(ctx, query,
		room.ID, room.RoomCode, room.RoomName, room.HostID, room.VideoID,
		room.VideoTitle, room.VideoDuration, room.ControlMode, room.MaxMembers,
		room.IsPublic, room.PasswordHash, room.State,
	).Scan(&room.CreatedAt)
}

func (r *RoomRepository) GetByCode(ctx context.Context, roomCode string) (*models.Room, error) {
	query := `
		SELECT id, room_code, room_name, host_id, video_id, video_title,
			video_duration, control_mode, max_members, is_public, password_hash,
			state, created_at, closed_at
		FROM rooms
		WHERE room_code = $1
	`

	room := &models.Room{}
	err := r.db.QueryRowContext(ctx, query, roomCode).Scan(
		&room.ID, &room.RoomCode, &room.RoomName, &room.HostID, &room.VideoID,
		&room.VideoTitle, &room.VideoDuration, &room.ControlMode, &room.MaxMembers,
		&room.IsPublic, &room.PasswordHash, &room.State, &room.CreatedAt, &room.ClosedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("room not found")
	}

	return room, err
}

func (r *RoomRepository) GetByID(ctx context.Context, roomID uuid.UUID) (*models.Room, error) {
	query := `
		SELECT id, room_code, room_name, host_id, video_id, video_title,
			video_duration, control_mode, max_members, is_public, password_hash,
			state, created_at, closed_at
		FROM rooms
		WHERE id = $1
	`

	room := &models.Room{}
	err := r.db.QueryRowContext(ctx, query, roomID).Scan(
		&room.ID, &room.RoomCode, &room.RoomName, &room.HostID, &room.VideoID,
		&room.VideoTitle, &room.VideoDuration, &room.ControlMode, &room.MaxMembers,
		&room.IsPublic, &room.PasswordHash, &room.State, &room.CreatedAt, &room.ClosedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("room not found")
	}

	return room, err
}

func (r *RoomRepository) Update(ctx context.Context, room *models.Room) error {
	query := `
		UPDATE rooms
		SET room_name = $1, control_mode = $2, max_members = $3,
			is_public = $4, state = $5
		WHERE id = $6
	`

	result, err := r.db.ExecContext(ctx, query,
		room.RoomName, room.ControlMode, room.MaxMembers,
		room.IsPublic, room.State, room.ID,
	)

	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return fmt.Errorf("room not found")
	}

	return nil
}

func (r *RoomRepository) Close(ctx context.Context, roomID uuid.UUID) error {
	query := `
		UPDATE rooms
		SET state = 'CLOSED', closed_at = CURRENT_TIMESTAMP
		WHERE id = $1
	`

	result, err := r.db.ExecContext(ctx, query, roomID)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return fmt.Errorf("room not found")
	}

	return nil
}

func (r *RoomRepository) AddMember(ctx context.Context, member *models.RoomMember) error {
	query := `
		INSERT INTO room_members (room_id, user_id, role, joined_at)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (room_id, user_id) DO UPDATE
		SET left_at = NULL, joined_at = $4
	`

	_, err := r.db.ExecContext(ctx, query,
		member.RoomID, member.UserID, member.Role, member.JoinedAt,
	)

	return err
}

func (r *RoomRepository) RemoveMember(ctx context.Context, roomID, userID uuid.UUID) error {
	query := `
		UPDATE room_members
		SET left_at = CURRENT_TIMESTAMP
		WHERE room_id = $1 AND user_id = $2
	`

	_, err := r.db.ExecContext(ctx, query, roomID, userID)
	return err
}

func (r *RoomRepository) GetMembers(ctx context.Context, roomID uuid.UUID) ([]models.RoomMember, error) {
	query := `
		SELECT room_id, user_id, role, joined_at, left_at
		FROM room_members
		WHERE room_id = $1 AND left_at IS NULL
		ORDER BY joined_at ASC
	`

	rows, err := r.db.QueryContext(ctx, query, roomID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var members []models.RoomMember
	for rows.Next() {
		var member models.RoomMember
		if err := rows.Scan(&member.RoomID, &member.UserID, &member.Role, &member.JoinedAt, &member.LeftAt); err != nil {
			return nil, err
		}
		members = append(members, member)
	}

	return members, rows.Err()
}

func (r *RoomRepository) GetMemberCount(ctx context.Context, roomID uuid.UUID) (int, error) {
	query := `
		SELECT COUNT(*)
		FROM room_members
		WHERE room_id = $1 AND left_at IS NULL
	`

	var count int
	err := r.db.QueryRowContext(ctx, query, roomID).Scan(&count)
	return count, err
}
