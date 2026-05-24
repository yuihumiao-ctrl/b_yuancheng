package services

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

type BilibiliService struct {
	client *http.Client
}

func NewBilibiliService() *BilibiliService {
	return &BilibiliService{
		client: &http.Client{},
	}
}

type VideoInfo struct {
	BVID     string `json:"bvid"`
	AID      int64  `json:"aid"`
	Title    string `json:"title"`
	Pic      string `json:"pic"`
	Duration int    `json:"duration"`
	Owner    struct {
		Mid  int64  `json:"mid"`
		Name string `json:"name"`
		Face string `json:"face"`
	} `json:"owner"`
	Pages []struct {
		CID      int64  `json:"cid"`
		Page     int    `json:"page"`
		Part     string `json:"part"`
		Duration int    `json:"duration"`
	} `json:"pages"`
}

type PlayURLResponse struct {
	Quality int      `json:"quality"`
	Format  string   `json:"format"`
	DURL    []DURLItem `json:"durl"`
	DASH    *DASHInfo  `json:"dash,omitempty"`
}

type DURLItem struct {
	URL        string   `json:"url"`
	BackupURL  []string `json:"backup_url"`
	Length     int64    `json:"length"`
	Size       int64    `json:"size"`
}

type DASHInfo struct {
	Video []DASHMedia `json:"video"`
	Audio []DASHMedia `json:"audio"`
}

type DASHMedia struct {
	ID        int      `json:"id"`
	BaseURL   string   `json:"base_url"`
	BackupURL []string `json:"backup_url"`
	Bandwidth int      `json:"bandwidth"`
	Codecs    string   `json:"codecs"`
}

func (s *BilibiliService) GetVideoInfo(bvid string) (*VideoInfo, error) {
	apiURL := fmt.Sprintf("https://api.bilibili.com/x/web-interface/view?bvid=%s", bvid)

	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// 设置请求头
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36")
	req.Header.Set("Referer", "https://www.bilibili.com/")

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch video info: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var result struct {
		Code    int        `json:"code"`
		Message string     `json:"message"`
		Data    *VideoInfo `json:"data"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if result.Code != 0 {
		return nil, fmt.Errorf("bilibili api error: %s (code: %d)", result.Message, result.Code)
	}

	return result.Data, nil
}

func (s *BilibiliService) GetPlayURL(bvid string, cid int64, quality int) (*PlayURLResponse, error) {
	// 构建请求URL
	params := url.Values{}
	params.Add("bvid", bvid)
	params.Add("cid", fmt.Sprintf("%d", cid))
	params.Add("qn", fmt.Sprintf("%d", quality))
	params.Add("fnver", "0")
	params.Add("fnval", "4048") // 支持DASH格式
	params.Add("fourk", "1")

	apiURL := fmt.Sprintf("https://api.bilibili.com/x/player/playurl?%s", params.Encode())

	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// 设置请求头（需要登录态才能获取高清视频）
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36")
	req.Header.Set("Referer", fmt.Sprintf("https://www.bilibili.com/video/%s", bvid))
	// 注意：生产环境需要添加Cookie来获取高清视频
	// req.Header.Set("Cookie", "your_bilibili_cookie")

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch play url: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var result struct {
		Code    int              `json:"code"`
		Message string           `json:"message"`
		Data    *PlayURLResponse `json:"data"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if result.Code != 0 {
		return nil, fmt.Errorf("bilibili api error: %s (code: %d)", result.Message, result.Code)
	}

	return result.Data, nil
}

// ProxyVideoStream 代理视频流（处理防盗链）
func (s *BilibiliService) ProxyVideoStream(videoURL string, w http.ResponseWriter, r *http.Request) error {
	req, err := http.NewRequest("GET", videoURL, nil)
	if err != nil {
		return fmt.Errorf("failed to create proxy request: %w", err)
	}

	// 复制必要的请求头
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
	req.Header.Set("Referer", "https://www.bilibili.com/")

	// 支持Range请求（视频拖动）
	if rangeHeader := r.Header.Get("Range"); rangeHeader != "" {
		req.Header.Set("Range", rangeHeader)
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to fetch video stream: %w", err)
	}
	defer resp.Body.Close()

	// 复制响应头
	for key, values := range resp.Header {
		for _, value := range values {
			w.Header().Add(key, value)
		}
	}

	w.WriteHeader(resp.StatusCode)

	// 流式传输视频数据
	_, err = io.Copy(w, resp.Body)
	return err
}
