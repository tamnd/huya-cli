package huya

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// ErrNotFound is returned when a room or resource is not found.
var ErrNotFound = errors.New("not found")

// Stream represents one live room entry from the Huya live list API.
type Stream struct {
	Rank             int    `json:"rank"`
	ID               int64  `json:"id"`
	Title            string `json:"title"`
	StreamerID       int64  `json:"streamer_id"`
	StreamerNickname string `json:"streamer_nickname"`
	StreamerAvatar   string `json:"streamer_avatar"`
	GameID           int    `json:"game_id"`
	GameName         string `json:"game_name"`
	ViewerCount      int64  `json:"viewer_count"`
	IsLive           bool   `json:"is_live"`
	ScreenshotURL    string `json:"screenshot_url"`
	StartTime        string `json:"start_time"` // RFC3339
	TotalFans        int64  `json:"total_fans"`
	TotalPlays       int64  `json:"total_plays"`
	URL              string `json:"url"`
}

// Game represents one game/category in the Huya game list.
type Game struct {
	Rank             int    `json:"rank"`
	ID               int    `json:"id"`
	Name             string `json:"name"`
	IconURL          string `json:"icon_url"`
	LiveRoomCount    int    `json:"live_room_count"`
	TotalViewerCount int64  `json:"total_viewer_count"`
}

// --- wire types (unexported) ---

type wireLiveListResp struct {
	Status  int          `json:"status"`
	Message string       `json:"message"`
	Data    wireLiveData `json:"data"`
}

type wireLiveData struct {
	Count int             `json:"count"`
	Datas []wireLiveRoom  `json:"datas"`
}

type wireLiveRoom struct {
	ProfileRoom    int64  `json:"profileRoom"`
	Introduction   string `json:"introduction"`
	UID            int64  `json:"uid"`
	Nick           string `json:"nick"`
	Avatar180      string `json:"avatar180"`
	GameID         int    `json:"gameId"`
	GameName       string `json:"gameName"`
	TotalCount     int64  `json:"totalCount"`
	Screenshot     string `json:"screenshot"`
	StartTime      int64  `json:"startTime"`
	Fans           int64  `json:"fans"`
	TotalPlayCount int64  `json:"totalPlayCount"`
}

type wireGameListResp struct {
	Status int          `json:"status"`
	Data   wireGameData `json:"data"`
}

type wireGameData struct {
	Count int        `json:"count"`
	Datas []wireGame `json:"datas"`
}

type wireGame struct {
	GameID     int    `json:"gameId"`
	GameName   string `json:"gameName"`
	GameIcon   string `json:"gameIcon"`
	RoomCount  int    `json:"roomCount"`
	TotalCount int64  `json:"totalCount"`
}

// --- converters ---

func wireToStream(r wireLiveRoom, rank int) Stream {
	startTime := ""
	if r.StartTime > 0 {
		startTime = time.Unix(r.StartTime, 0).UTC().Format(time.RFC3339)
	}
	return Stream{
		Rank:             rank,
		ID:               r.ProfileRoom,
		Title:            r.Introduction,
		StreamerID:       r.UID,
		StreamerNickname: r.Nick,
		StreamerAvatar:   r.Avatar180,
		GameID:           r.GameID,
		GameName:         r.GameName,
		ViewerCount:      r.TotalCount,
		IsLive:           true,
		ScreenshotURL:    r.Screenshot,
		StartTime:        startTime,
		TotalFans:        r.Fans,
		TotalPlays:       r.TotalPlayCount,
		URL:              fmt.Sprintf("https://www.huya.com/%d", r.ProfileRoom),
	}
}

func wireToGame(g wireGame, rank int) Game {
	return Game{
		Rank:             rank,
		ID:               g.GameID,
		Name:             g.GameName,
		IconURL:          g.GameIcon,
		LiveRoomCount:    g.RoomCount,
		TotalViewerCount: g.TotalCount,
	}
}

// parseSearchPage extracts stream stubs from the Huya search HTML page.
// Returns empty slice if no streams found (graceful degradation).
func parseSearchPage(body []byte, query string, limit int) []Stream {
	// Simple fallback: return empty (search HTML requires JS rendering)
	_ = body
	_ = query
	_ = limit
	return []Stream{}
}

// fmtViewers formats a viewer count as a human-readable string.
func fmtViewers(n int64) string {
	if n >= 10000 {
		return fmt.Sprintf("%.1f万", float64(n)/10000)
	}
	s := fmt.Sprintf("%d", n)
	// insert commas
	var parts []string
	for len(s) > 3 {
		parts = append([]string{s[len(s)-3:]}, parts...)
		s = s[:len(s)-3]
	}
	parts = append([]string{s}, parts...)
	return strings.Join(parts, ",")
}
