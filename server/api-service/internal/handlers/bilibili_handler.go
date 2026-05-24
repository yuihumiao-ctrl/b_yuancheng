package handlers

import (
	"net/http"
	"strconv"

	"bilibili-watch-party/api-service/internal/services"

	"github.com/gin-gonic/gin"
)

type BilibiliHandler struct {
	bilibiliService *services.BilibiliService
}

func NewBilibiliHandler(bilibiliService *services.BilibiliService) *BilibiliHandler {
	return &BilibiliHandler{
		bilibiliService: bilibiliService,
	}
}

// GetVideoInfo 获取B站视频信息
func (h *BilibiliHandler) GetVideoInfo(c *gin.Context) {
	bvid := c.Param("bvid")

	videoInfo, err := h.bilibiliService.GetVideoInfo(bvid)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, videoInfo)
}

// GetPlayURL 获取视频播放地址
func (h *BilibiliHandler) GetPlayURL(c *gin.Context) {
	bvid := c.Param("bvid")
	cidStr := c.Query("cid")
	qualityStr := c.DefaultQuery("quality", "80")

	cid, err := strconv.ParseInt(cidStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid cid"})
		return
	}

	quality, err := strconv.Atoi(qualityStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid quality"})
		return
	}

	playURL, err := h.bilibiliService.GetPlayURL(bvid, cid, quality)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, playURL)
}

// ProxyVideo 代理视频流
func (h *BilibiliHandler) ProxyVideo(c *gin.Context) {
	videoURL := c.Query("url")
	if videoURL == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing video url"})
		return
	}

	if err := h.bilibiliService.ProxyVideoStream(videoURL, c.Writer, c.Request); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
}
