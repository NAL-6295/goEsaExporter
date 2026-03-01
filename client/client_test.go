package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/NAL-6295/goEsaExporter/config"
	"github.com/NAL-6295/goEsaExporter/model"
)

func TestFetchPosts(t *testing.T) {
	expected := model.Posts{
		Posts: []model.Post{
			{Number: 1, Name: "Test Post", FullName: "category/Test Post", BodyMd: "# Hello"},
		},
		TotalCount: 1,
		Page:       1,
		NextPage:   0,
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-token" {
			t.Errorf("unexpected authorization header: %s", r.Header.Get("Authorization"))
		}
		if r.URL.Path != "/teams/myteam/posts" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.URL.Query().Get("page") != "1" {
			t.Errorf("unexpected page: %s", r.URL.Query().Get("page"))
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(expected)
	}))
	defer server.Close()

	c := &Client{
		httpClient: server.Client(),
		token:      "test-token",
		endpoint:   server.URL,
		team:       "myteam",
	}

	posts, err := c.FetchPosts(context.Background(), 1)
	if err != nil {
		t.Fatalf("FetchPosts() error = %v", err)
	}

	if len(posts.Posts) != 1 {
		t.Fatalf("expected 1 post, got %d", len(posts.Posts))
	}
	if posts.Posts[0].Number != 1 {
		t.Errorf("expected post number 1, got %d", posts.Posts[0].Number)
	}
	if posts.Posts[0].Name != "Test Post" {
		t.Errorf("expected post name 'Test Post', got %q", posts.Posts[0].Name)
	}
	if posts.NextPage != 0 {
		t.Errorf("expected next page 0, got %d", posts.NextPage)
	}
}

func TestFetchPostsServerError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	c := &Client{
		httpClient: server.Client(),
		token:      "test-token",
		endpoint:   server.URL,
		team:       "myteam",
	}

	_, err := c.FetchPosts(context.Background(), 1)
	if err == nil {
		t.Fatal("expected error for 500 response, got nil")
	}
}

func TestNew(t *testing.T) {
	cfg := &config.Config{
		Token: "my-token",
		Team:  "my-team",
	}
	c := New(cfg)
	if c.token != "my-token" {
		t.Errorf("expected token 'my-token', got %q", c.token)
	}
	if c.team != "my-team" {
		t.Errorf("expected team 'my-team', got %q", c.team)
	}
	if c.endpoint != config.Endpoint {
		t.Errorf("expected endpoint %q, got %q", config.Endpoint, c.endpoint)
	}
}
