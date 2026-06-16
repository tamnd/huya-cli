package huya

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLiveList(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"status":200,"message":"success","data":{"count":1,"datas":[
			{"profileRoom":9876543,"introduction":"Road to Challenger","uid":111,"nick":"Super",
			 "avatar180":"https://x.com/a.jpg","gameId":2336,"gameName":"英雄联盟",
			 "totalCount":98765,"screenshot":"https://x.com/s.jpg",
			 "startTime":1718000000,"fans":12000,"totalPlayCount":9999}
		]}}`)
	}))
	defer srv.Close()

	cfg := DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0
	c := NewClientWithConfig(cfg)
	rooms, err := c.Live(context.Background(), 0, 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(rooms) != 1 {
		t.Fatalf("got %d rooms, want 1", len(rooms))
	}
	if rooms[0].ID != 9876543 {
		t.Fatalf("got ID %d, want 9876543", rooms[0].ID)
	}
	if rooms[0].GameName != "英雄联盟" {
		t.Fatalf("got game %q, want 英雄联盟", rooms[0].GameName)
	}
	if rooms[0].ViewerCount != 98765 {
		t.Fatalf("got viewer_count %d, want 98765", rooms[0].ViewerCount)
	}
	if !rooms[0].IsLive {
		t.Fatal("expected is_live=true")
	}
	if rooms[0].Rank != 1 {
		t.Fatalf("got rank %d, want 1", rooms[0].Rank)
	}
}

func TestRoom(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"status":200,"data":{"count":1,"datas":[
			{"profileRoom":1234567,"introduction":"Title","uid":222,"nick":"Streamer",
			 "avatar180":"","gameId":616,"gameName":"王者荣耀","totalCount":5000,
			 "screenshot":"","startTime":1718001000,"fans":50000,"totalPlayCount":100000}
		]}}`)
	}))
	defer srv.Close()

	cfg := DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0
	c := NewClientWithConfig(cfg)
	stream, err := c.Room(context.Background(), 1234567)
	if err != nil {
		t.Fatal(err)
	}
	if stream.ID != 1234567 {
		t.Fatalf("got ID %d, want 1234567", stream.ID)
	}
	if stream.GameName != "王者荣耀" {
		t.Fatalf("got game %q", stream.GameName)
	}
}

func TestRoomNotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"status":200,"data":{"count":0,"datas":[]}}`)
	}))
	defer srv.Close()

	cfg := DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0
	c := NewClientWithConfig(cfg)
	_, err := c.Room(context.Background(), 9999999)
	if err != ErrNotFound {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestGames(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"status":200,"data":{"count":2,"datas":[
			{"gameId":2336,"gameName":"英雄联盟","gameIcon":"https://x.com/i.png","roomCount":312,"totalCount":540000},
			{"gameId":616,"gameName":"王者荣耀","gameIcon":"https://x.com/j.png","roomCount":287,"totalCount":480000}
		]}}`)
	}))
	defer srv.Close()

	cfg := DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0
	c := NewClientWithConfig(cfg)
	games, err := c.Games(context.Background(), 50)
	if err != nil {
		t.Fatal(err)
	}
	if len(games) != 2 {
		t.Fatalf("got %d games, want 2", len(games))
	}
	if games[0].ID != 2336 {
		t.Fatalf("got game ID %d, want 2336", games[0].ID)
	}
	if games[1].Name != "王者荣耀" {
		t.Fatalf("got game name %q", games[1].Name)
	}
}

func TestRetryOn503(t *testing.T) {
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if hits < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"status":200,"data":{"count":0,"datas":[]}}`)
	}))
	defer srv.Close()

	cfg := DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0
	cfg.Retries = 5
	c := NewClientWithConfig(cfg)
	_, err := c.Live(context.Background(), 0, 10)
	if err != nil {
		t.Fatal(err)
	}
	if hits != 3 {
		t.Fatalf("want 3 hits, got %d", hits)
	}
}
