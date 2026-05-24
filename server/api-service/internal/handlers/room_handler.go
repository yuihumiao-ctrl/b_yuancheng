package handlers

import (
	"net/http"

	"bilibili-watch-party/api-service/internal/models"
	"bilibili-watch-party/api-service/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type RoomHandler struct {
	roomService *services.RoomService
}

func NewRoomHandler(roomService *services.RoomService) *RoomHandler {
	return &RoomHandler{
		roomService: roomService,
	}
}

// CreateRoom 创建房间
func (h *RoomHandler) CreateRoom(c *gin.Context) {
	var req models.CreateRoomRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// TODO: 从JWT token获取用户ID，这里暂时使用临时ID
	hostID := uuid.New()

	room, err := h.roomService.CreateRoom(c.Request.Context(), hostID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, room)
}

// GetRoom 获取房间信息
func (h *RoomHandler) GetRoom(c *gin.Context) {
	roomCode := c.Param("roomCode")

	room, err := h.roomService.GetRoom(c.Request.Context(), roomCode)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "room not found"})
		return
	}

	c.JSON(http.StatusOK, room)
}

// JoinRoom 加入房间
func (h *RoomHandler) JoinRoom(c *gin.Context) {
	roomCode := c.Param("roomCode")

	var req models.JoinRoomRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// TODO: 从JWT token获取用户ID
	userID := uuid.New()

	if err := h.roomService.JoinRoom(c.Request.Context(), userID, roomCode, req.Password); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "joined successfully"})
}

// LeaveRoom 离开房间
func (h *RoomHandler) LeaveRoom(c *gin.Context) {
	roomCode := c.Param("roomCode")

	// TODO: 从JWT token获取用户ID
	userID := uuid.New()

	if err := h.roomService.LeaveRoom(c.Request.Context(), userID, roomCode); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "left successfully"})
}

// GetRoomMembers 获取房间成员列表
func (h *RoomHandler) GetRoomMembers(c *gin.Context) {
	roomCode := c.Param("roomCode")

	members, err := h.roomService.GetRoomMembers(c.Request.Context(), roomCode)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"members": members})
}

// UpdateRoom 更新房间设置
func (h *RoomHandler) UpdateRoom(c *gin.Context) {
	roomCode := c.Param("roomCode")

	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// TODO: 从JWT token获取用户ID
	hostID := uuid.New()

	if err := h.roomService.UpdateRoom(c.Request.Context(), roomCode, hostID, updates); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "updated successfully"})
}

// CloseRoom 关闭房间
func (h *RoomHandler) CloseRoom(c *gin.Context) {
	roomCode := c.Param("roomCode")

	// TODO: 从JWT token获取用户ID
	hostID := uuid.New()

	if err := h.roomService.CloseRoom(c.Request.Context(), roomCode, hostID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "closed successfully"})
}
